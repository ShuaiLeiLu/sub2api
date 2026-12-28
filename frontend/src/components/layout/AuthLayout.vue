<template>
  <div class="safe-top safe-bottom relative flex min-h-[100dvh] items-center justify-center overflow-hidden bg-[#EDF2F9] p-4">
    <!-- macOS 26 Tahoe Liquid Glass Backdrop -->
    <div class="auth-glass-glow pointer-events-none absolute inset-0" aria-hidden="true"></div>

    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-md">
      <!-- Logo/Brand -->
      <div class="mb-7 text-center">
        <template v-if="settingsLoaded">
          <div
            class="mb-4 inline-flex h-16 w-16 items-center justify-center overflow-hidden rounded-[18px] bg-white p-1.5 shadow-card"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="mb-1.5 text-3xl font-bold tracking-tight text-[#1D1D1F]">
            {{ siteName }}
          </h1>
          <p class="text-sm text-[#6E6E73]">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Card Container -->
      <div class="glass-card rounded-[22px] p-6 sm:p-8">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm text-[#6E6E73]">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-7 text-center text-xs text-[#8E8E93]">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-glass-glow {
  background:
    radial-gradient(55% 48% at 18% 14%, rgba(114, 194, 255, 0.38), transparent 68%),
    radial-gradient(48% 44% at 84% 18%, rgba(154, 178, 255, 0.32), transparent 68%),
    radial-gradient(46% 48% at 72% 84%, rgba(103, 224, 238, 0.26), transparent 70%),
    linear-gradient(180deg, #eaf1fb 0%, #f1f5fb 50%, #e9f2f9 100%);
}
</style>
