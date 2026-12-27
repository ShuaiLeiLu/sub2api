<template>
  <div class="safe-top safe-bottom relative flex min-h-[100dvh] items-center justify-center overflow-hidden bg-white p-4">
    <!-- Spark Soft Atmospheric Glow (DESIGN.md §2.3) -->
    <div class="auth-spark-glow pointer-events-none absolute inset-0" aria-hidden="true"></div>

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
      <div class="card rounded-[20px] p-6 sm:p-8">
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
.auth-spark-glow {
  background:
    radial-gradient(50% 42% at 25% 18%, rgba(0, 194, 255, 0.2), transparent 70%),
    radial-gradient(45% 40% at 52% 12%, rgba(47, 107, 255, 0.16), transparent 70%),
    radial-gradient(46% 42% at 76% 20%, rgba(138, 63, 252, 0.16), transparent 70%),
    radial-gradient(42% 38% at 64% 32%, rgba(255, 79, 163, 0.14), transparent 70%);
}
</style>
