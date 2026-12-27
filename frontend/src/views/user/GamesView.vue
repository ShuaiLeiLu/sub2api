<template>
  <AppLayout>
    <div class="games-embed-layout -m-3 sm:-m-4 md:-m-6 lg:-m-8">
      <iframe
        ref="frameRef"
        :src="initialFrameUrl"
        class="games-embed-frame"
        allowfullscreen
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { refreshAuthTokens } from '@/api/tokenRefresh'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const frameRef = ref<HTMLIFrameElement | null>(null)

const PATH_TO_TAB: Record<string, string> = {
  '/games': 'hub',
  '/games/wzq': 'gomoku',
  '/games/go': 'go',
  '/games/xiangqi': 'xiangqi',
  '/games/junqi': 'junqi',
  '/games/ddz': 'ddz',
  '/games/rewards': 'rewards'
}

function tabFromPath(path: string): string {
  const clean = path.replace(/\/+$/, '') || '/games'
  return PATH_TO_TAB[clean] ?? 'hub'
}

function buildInitialFrameUrl(): string {
  const params = new URLSearchParams()
  params.set('tab', tabFromPath(route.path))
  const room = typeof route.query.room === 'string' ? route.query.room : ''
  const view = typeof route.query.view === 'string' ? route.query.view : ''
  if (room) params.set('room', room)
  if (view === 'watch') params.set('view', 'watch')
  return `/games-app/index.html?${params.toString()}`
}

const initialFrameUrl = buildInitialFrameUrl()
let syncingFromFrame = false

function clearStaleSessionIfUnchanged(failedAccessToken: string, prevRefreshToken: string | null) {
  const currentAccess = (localStorage.getItem('auth_token') || '').trim()
  const currentRefresh = localStorage.getItem('refresh_token')
  if (failedAccessToken && currentAccess && currentAccess !== failedAccessToken) {
    return false
  }
  if (prevRefreshToken && currentRefresh && currentRefresh !== prevRefreshToken) {
    return false
  }
  localStorage.removeItem('auth_token')
  localStorage.removeItem('refresh_token')
  localStorage.removeItem('auth_user')
  localStorage.removeItem('token_expires_at')
  authStore.token = null
  authStore.user = null
  return true
}

async function handleFrameRefreshToken(requestId: string, failedAccessToken: string) {
  const reply = (payload: Record<string, unknown>) => {
    frameRef.value?.contentWindow?.postMessage(
      { type: 'games:refresh-token-result', requestId, ...payload },
      window.location.origin
    )
  }

  const prevRefreshToken = localStorage.getItem('refresh_token')
  try {
    const tokens = await refreshAuthTokens({ failedAccessToken: failedAccessToken || null })
    authStore.token = tokens.access_token
    reply({ ok: true, token: tokens.access_token })
  } catch (error) {
    const latestAccess = (localStorage.getItem('auth_token') || '').trim()
    if (latestAccess && latestAccess !== failedAccessToken) {
      authStore.token = latestAccess
      reply({ ok: true, token: latestAccess })
      return
    }
    if (axios.isAxiosError(error)) {
      const status = error.response?.status ?? 0
      if (status === 0 || status === 429 || status >= 500) {
        reply({ ok: false, authRejected: false })
        return
      }
    }
    const cleared = clearStaleSessionIfUnchanged(failedAccessToken, prevRefreshToken)
    reply({ ok: false, authCleared: cleared, authRejected: true })
  }
}

function handleFrameMessage(event: MessageEvent) {
  if (event.origin !== window.location.origin) return
  const msg = event.data
  if (!msg || typeof msg !== 'object') return

  if (msg.type === 'games:refresh-token' && typeof msg.requestId === 'string') {
    void handleFrameRefreshToken(
      msg.requestId,
      typeof msg.failedAccessToken === 'string' ? msg.failedAccessToken : ''
    )
    return
  }

  if (msg.type === 'games:auth-expired') {
    const failed = typeof msg.failedAccessToken === 'string' ? msg.failedAccessToken : ''
    clearStaleSessionIfUnchanged(failed, localStorage.getItem('refresh_token'))
    return
  }

  if (msg.type === 'games:navigate-host' && typeof msg.path === 'string' && msg.path.startsWith('/')) {
    router.push(msg.path)
    return
  }

  if (msg.type === 'games:route' && typeof msg.path === 'string' && msg.path.startsWith('/games')) {
    const query: Record<string, string> = {}
    if (msg.room) query.room = String(msg.room)
    if (msg.watch) query.view = 'watch'
    const currentRoom = typeof route.query.room === 'string' ? route.query.room : undefined
    const currentView = typeof route.query.view === 'string' ? route.query.view : undefined
    if (route.path === msg.path && currentRoom === query.room && currentView === query.view) {
      return
    }
    syncingFromFrame = true
    router.replace({ path: msg.path, query }).finally(() => {
      syncingFromFrame = false
    })
  }
}

watch(
  () => [route.path, route.query.room, route.query.view],
  () => {
    if (syncingFromFrame) return
    frameRef.value?.contentWindow?.postMessage(
      {
        type: 'games:navigate',
        view: tabFromPath(route.path),
        room: typeof route.query.room === 'string' ? route.query.room : null,
        watch: route.query.view === 'watch'
      },
      window.location.origin
    )
  }
)

watch(
  () => [authStore.isAuthenticated, authStore.user?.id ?? null],
  () => {
    frameRef.value?.contentWindow?.postMessage(
      { type: 'games:auth-changed' },
      window.location.origin
    )
  }
)

onMounted(() => {
  window.addEventListener('message', handleFrameMessage)
})

onUnmounted(() => {
  window.removeEventListener('message', handleFrameMessage)
})
</script>

<style scoped>
.games-embed-layout {
  display: flex;
  flex-direction: column;
  height: calc(100dvh - 3.75rem - env(safe-area-inset-top, 0px));
  min-height: 540px;
}

.games-embed-frame {
  width: 100%;
  height: 100%;
  border: 0;
  display: block;
  background: transparent;
}
</style>
