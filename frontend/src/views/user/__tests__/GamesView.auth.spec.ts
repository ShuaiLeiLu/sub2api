import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import GamesView from '../GamesView.vue'
import { useAuthStore } from '@/stores/auth'

const { refreshAuthTokens, push, replace } = vi.hoisted(() => ({
  refreshAuthTokens: vi.fn(),
  push: vi.fn(),
  replace: vi.fn(() => Promise.resolve())
}))

const mockRoute = reactive({
  path: '/games',
  query: {} as Record<string, string>
})

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
  useRouter: () => ({ push, replace })
}))

vi.mock('@/api/tokenRefresh', () => ({
  refreshAuthTokens,
  getStoredUserID: () => null
}))

enableAutoUnmount(afterEach)

describe('GamesView auth bridge', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    localStorage.clear()
    mockRoute.path = '/games'
    mockRoute.query = {}
  })

  it('refreshes JWT when iframe requests games:refresh-token and syncs authStore', async () => {
    const authStore = useAuthStore()
    authStore.token = 'expired-jwt'
    localStorage.setItem('auth_token', 'expired-jwt')
    localStorage.setItem('refresh_token', 'refresh-1')

    refreshAuthTokens.mockResolvedValue({
      access_token: 'fresh-jwt',
      refresh_token: 'refresh-2',
      expires_in: 3600,
      token_type: 'Bearer'
    })

    const wrapper = mount(GamesView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } }
    })

    const postMessage = vi.fn()
    const iframe = wrapper.get('iframe').element as HTMLIFrameElement
    Object.defineProperty(iframe, 'contentWindow', {
      value: { postMessage },
      configurable: true
    })

    window.dispatchEvent(
      new MessageEvent('message', {
        origin: window.location.origin,
        data: {
          type: 'games:refresh-token',
          requestId: 'req-1',
          failedAccessToken: 'expired-jwt'
        }
      })
    )
    await flushPromises()

    expect(refreshAuthTokens).toHaveBeenCalledWith({ failedAccessToken: 'expired-jwt' })
    expect(authStore.token).toBe('fresh-jwt')
    expect(postMessage).toHaveBeenCalledWith(
      { type: 'games:refresh-token-result', requestId: 'req-1', ok: true, token: 'fresh-jwt' },
      window.location.origin
    )
    // Same user rotating token must not trigger unnecessary games:auth-changed SSE reconnect.
    expect(postMessage).not.toHaveBeenCalledWith(
      { type: 'games:auth-changed' },
      window.location.origin
    )
  })

  it('clears stale session and reports authCleared when refresh is rejected', async () => {
    const authStore = useAuthStore()
    authStore.token = 'dead-jwt'
    authStore.user = { id: 7, email: 'a@b.com', username: 'alice', role: 'user' } as any
    localStorage.setItem('auth_token', 'dead-jwt')
    localStorage.setItem('refresh_token', 'dead-refresh')

    refreshAuthTokens.mockRejectedValue(new Error('Refresh rejected'))

    const wrapper = mount(GamesView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } }
    })

    const postMessage = vi.fn()
    const iframe = wrapper.get('iframe').element as HTMLIFrameElement
    Object.defineProperty(iframe, 'contentWindow', {
      value: { postMessage },
      configurable: true
    })

    window.dispatchEvent(
      new MessageEvent('message', {
        origin: window.location.origin,
        data: {
          type: 'games:refresh-token',
          requestId: 'req-2',
          failedAccessToken: 'dead-jwt'
        }
      })
    )
    await flushPromises()

    expect(authStore.token).toBeNull()
    expect(authStore.user).toBeNull()
    expect(localStorage.getItem('auth_token')).toBeNull()
    expect(postMessage).toHaveBeenCalledWith(
      {
        type: 'games:refresh-token-result',
        requestId: 'req-2',
        ok: false,
        authCleared: true,
        authRejected: true
      },
      window.location.origin
    )
  })
})
