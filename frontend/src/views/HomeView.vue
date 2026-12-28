<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="hasHomeContent" class="min-h-[100dvh]">
    <!-- iframe mode -->
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- HTML mode - SECURITY: homeContent is admin-only setting, XSS risk is acceptable -->
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- Compact Home Page -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="safe-top safe-bottom flex min-h-[100dvh] flex-col bg-white text-[#1D1D1F]"
  >
    <header class="border-b border-black/[0.08] px-4 py-4 sm:px-6">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-3">
          <img
            :src="siteLogo || '/logo.svg'"
            alt="Logo"
            class="h-9 w-9 shrink-0 rounded-[10px] object-contain"
          />
          <span class="min-w-0 truncate text-base font-semibold tracking-tight">{{ siteName }}</span>
        </div>
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F]"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-full px-3 text-sm font-medium text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F]"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="md" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <router-link
            to="/iq-tests"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-full px-3 text-sm font-medium text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F]"
            :title="t('nav.iqTests')"
          >
            <Icon name="beaker" size="md" />
            <span class="hidden sm:inline">{{ t('nav.iqTests') }}</span>
          </router-link>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="btn btn-primary btn-sm min-h-10 px-4 text-sm"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="min-w-0 max-w-2xl text-center">
        <img
          :src="siteLogo || '/logo.svg'"
          alt="Logo"
          class="mx-auto mb-6 h-20 w-20 rounded-[20px] object-contain shadow-card"
        />
        <h1 class="[overflow-wrap:anywhere] text-3xl font-bold tracking-tight md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap [overflow-wrap:anywhere] text-base text-[#6E6E73]">{{ siteSubtitle }}</p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="btn btn-primary mt-8 min-h-11 px-6 text-sm"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
      </div>
    </main>

    <footer class="min-w-0 border-t border-black/[0.08] px-4 py-5 text-center text-sm text-[#6E6E73] [overflow-wrap:anywhere] sm:px-6">
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <!-- Default Home Page -->
  <div
    v-else
    class="safe-top safe-bottom relative flex min-h-[100svh] flex-col overflow-x-clip bg-[#EDF2F9] text-[#141C2B]"
  >
    <!-- macOS 26 Tahoe Liquid Glass Atmosphere -->
    <div class="home-spark-glow pointer-events-none fixed inset-0" aria-hidden="true"></div>

    <!-- Header -->
    <header class="relative z-20 px-4 py-4 sm:px-6">
      <nav class="glass mx-auto flex max-w-6xl items-center justify-between rounded-full border border-black/[0.08] px-4 py-2.5 shadow-glass-sm sm:px-5">
        <!-- Logo -->
        <div class="flex items-center gap-2.5">
          <div class="h-9 w-9 overflow-hidden rounded-[10px] bg-white shadow-sm">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <span class="hidden text-sm font-bold tracking-tight text-[#1D1D1F] sm:inline">{{ siteName }}</span>
        </div>

        <!-- Nav Actions -->
        <div class="flex items-center gap-1.5 sm:gap-2.5">
          <!-- Language Switcher -->
          <LocaleSwitcher />

          <!-- Doc Link -->
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-9 w-9 items-center justify-center rounded-full text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F]"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>

          <!-- Model Plaza Link -->
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="inline-flex h-9 items-center gap-1.5 rounded-full px-3 text-sm font-medium text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F]"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="md" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>

          <!-- IQ Test Lab Link -->
          <router-link
            to="/iq-tests"
            class="inline-flex h-9 items-center gap-1.5 rounded-full px-3 text-sm font-medium text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F]"
            :title="t('nav.iqTests')"
          >
            <Icon name="beaker" size="md" />
            <span class="hidden sm:inline">{{ t('nav.iqTests') }}</span>
          </router-link>

          <!-- Login / Dashboard Button -->
          <router-link
            v-if="isAuthenticated"
            :to="dashboardPath"
            class="inline-flex h-9 items-center gap-1.5 rounded-full bg-primary-600 py-1 pl-1.5 pr-3 text-white transition-colors hover:bg-primary-700"
          >
            <span
              class="flex h-6 w-6 items-center justify-center rounded-full bg-white/20 text-[11px] font-bold text-white"
            >
              {{ userInitial }}
            </span>
            <span class="text-xs font-semibold">{{ t('home.dashboard') }}</span>
            <svg
              class="h-3 w-3 text-white/80"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2.2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M4.5 19.5l15-15m0 0H8.25m11.25 0v11.25"
              />
            </svg>
          </router-link>
          <router-link
            v-else
            to="/login"
            class="inline-flex h-9 items-center rounded-full bg-primary-600 px-4 text-xs font-semibold text-white transition-colors hover:bg-primary-700"
          >
            {{ t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <!-- Main Content -->
    <main class="relative z-10 flex-1 px-4 py-12 sm:px-6 sm:py-16">
      <div class="mx-auto max-w-6xl">
        <!-- Hero Section - Left/Right Layout (preserved) -->
        <div class="mb-12 flex flex-col items-center justify-between gap-10 lg:flex-row lg:gap-16">
          <!-- Left: Text Content -->
          <div class="flex-1 text-center lg:text-left">
            <h1
              class="mb-4 text-4xl font-bold tracking-tight text-[#1D1D1F] md:text-5xl lg:text-6xl"
            >
              <span class="text-spark">{{ siteName }}</span>
            </h1>
            <p class="mb-8 text-base leading-relaxed text-[#6E6E73] sm:text-lg md:text-xl">
              {{ siteSubtitle }}
            </p>

            <!-- CTA Button -->
            <div>
              <router-link
                :to="isAuthenticated ? dashboardPath : '/login'"
                class="btn btn-primary btn-lg px-8 text-base"
              >
                {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
                <Icon name="arrowRight" size="md" class="ml-1" :stroke-width="2" />
              </router-link>
            </div>
          </div>

          <!-- Right: Terminal Animation -->
          <div class="flex w-full flex-1 justify-center lg:w-auto lg:justify-end">
            <div class="terminal-container w-full max-w-[420px]">
              <div class="terminal-window">
                <!-- Window header -->
                <div class="terminal-header">
                  <div class="terminal-buttons">
                    <span class="btn-close"></span>
                    <span class="btn-minimize"></span>
                    <span class="btn-maximize"></span>
                  </div>
                  <span class="terminal-title">terminal</span>
                </div>
                <!-- Terminal content -->
                <div class="terminal-body">
                  <div class="code-line line-1">
                    <span class="code-prompt">$</span>
                    <span class="code-cmd">curl</span>
                    <span class="code-flag">-X POST</span>
                    <span class="code-url">/v1/messages</span>
                  </div>
                  <div class="code-line line-2">
                    <span class="code-comment"># Routing to upstream...</span>
                  </div>
                  <div class="code-line line-3">
                    <span class="code-success">200 OK</span>
                    <span class="code-response">{ "content": "Hello!" }</span>
                  </div>
                  <div class="code-line line-4">
                    <span class="code-prompt">$</span>
                    <span class="cursor"></span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Feature Tags - Centered -->
        <div class="mb-12 flex flex-wrap items-center justify-center gap-3 md:gap-4">
          <div
            class="inline-flex items-center gap-2.5 rounded-full border border-white/80 bg-white/65 px-4 py-2 shadow-card backdrop-blur-xl"
          >
            <Icon name="swap" size="sm" class="text-[#0071E3]" />
            <span class="text-sm font-medium text-[#141C2B]">{{
              t('home.tags.subscriptionToApi')
            }}</span>
          </div>
          <div
            class="inline-flex items-center gap-2.5 rounded-full border border-white/80 bg-white/65 px-4 py-2 shadow-card backdrop-blur-xl"
          >
            <Icon name="shield" size="sm" class="text-[#059669]" />
            <span class="text-sm font-medium text-[#141C2B]">{{
              t('home.tags.stickySession')
            }}</span>
          </div>
          <div
            class="inline-flex items-center gap-2.5 rounded-full border border-white/80 bg-white/65 px-4 py-2 shadow-card backdrop-blur-xl"
          >
            <Icon name="chart" size="sm" class="text-[#4F46E5]" />
            <span class="text-sm font-medium text-[#141C2B]">{{
              t('home.tags.realtimeBilling')
            }}</span>
          </div>
        </div>

        <!-- Features Grid -->
        <div class="mb-14 grid gap-6 md:grid-cols-3">
          <!-- Feature 1: Unified Gateway -->
          <div class="card card-hover p-6">
            <div class="module-tile module-tile-lg module-tile-blue mb-4">
              <Icon name="server" size="md" />
            </div>
            <h3 class="mb-2 text-lg font-semibold tracking-tight text-[#141C2B]">
              {{ t('home.features.unifiedGateway') }}
            </h3>
            <p class="text-sm leading-relaxed text-[#536075]">
              {{ t('home.features.unifiedGatewayDesc') }}
            </p>
          </div>

          <!-- Feature 2: Account Pool -->
          <div class="card card-hover p-6">
            <div class="module-tile module-tile-lg module-tile-emerald mb-4">
              <svg
                class="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.75"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M18 18.72a9.094 9.094 0 003.741-.479 3 3 0 00-4.682-2.72m.94 3.198l.001.031c0 .225-.012.447-.037.666A11.944 11.944 0 0112 21c-2.17 0-4.207-.576-5.963-1.584A6.062 6.062 0 016 18.719m12 0a5.971 5.971 0 00-.941-3.197m0 0A5.995 5.995 0 0012 12.75a5.995 5.995 0 00-5.058 2.772m0 0a3 3 0 00-4.681 2.72 8.986 8.986 0 003.74.477m.94-3.197a5.971 5.971 0 00-.94 3.197M15 6.75a3 3 0 11-6 0 3 3 0 016 0zm6 3a2.25 2.25 0 11-4.5 0 2.25 2.25 0 014.5 0zm-13.5 0a2.25 2.25 0 11-4.5 0 2.25 2.25 0 014.5 0z"
                />
              </svg>
            </div>
            <h3 class="mb-2 text-lg font-semibold tracking-tight text-[#141C2B]">
              {{ t('home.features.multiAccount') }}
            </h3>
            <p class="text-sm leading-relaxed text-[#536075]">
              {{ t('home.features.multiAccountDesc') }}
            </p>
          </div>

          <!-- Feature 3: Billing & Quota -->
          <div class="card card-hover p-6">
            <div class="module-tile module-tile-lg module-tile-indigo mb-4">
              <svg
                class="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.75"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M2.25 18.75a60.07 60.07 0 0115.797 2.101c.727.198 1.453-.342 1.453-1.096V18.75M3.75 4.5v.75A.75.75 0 013 6h-.75m0 0v-.375c0-.621.504-1.125 1.125-1.125H20.25M2.25 6v9m18-10.5v.75c0 .414.336.75.75.75h.75m-1.5-1.5h.375c.621 0 1.125.504 1.125 1.125v9.75c0 .621-.504 1.125-1.125 1.125h-.375m1.5-1.5H21a.75.75 0 00-.75.75v.75m0 0H3.75m0 0h-.375a1.125 1.125 0 01-1.125-1.125V15m1.5 1.5v-.75A.75.75 0 003 15h-.75M15 10.5a3 3 0 11-6 0 3 3 0 016 0zm3 0h.008v.008H18V10.5zm-12 0h.008v.008H6V10.5z"
                />
              </svg>
            </div>
            <h3 class="mb-2 text-lg font-semibold tracking-tight text-[#141C2B]">
              {{ t('home.features.balanceQuota') }}
            </h3>
            <p class="text-sm leading-relaxed text-[#536075]">
              {{ t('home.features.balanceQuotaDesc') }}
            </p>
          </div>
        </div>

        <!-- Supported Providers -->
        <div class="mb-7 text-center">
          <h2 class="mb-2 text-2xl font-bold tracking-tight text-[#1D1D1F]">
            {{ t('home.providers.title') }}
          </h2>
          <p class="text-sm text-[#6E6E73]">
            {{ t('home.providers.description') }}
          </p>
        </div>

        <div class="mb-14 flex flex-wrap items-center justify-center gap-3">
          <!-- Claude - Supported -->
          <div class="flex items-center gap-2.5 rounded-full border border-black/[0.06] bg-white/85 px-4 py-2 shadow-card">
            <div class="flex h-7 w-7 items-center justify-center rounded-full bg-[#1D1D1F]">
              <span class="text-xs font-bold text-white">C</span>
            </div>
            <span class="text-sm font-semibold text-[#1D1D1F]">{{ t('home.providers.claude') }}</span>
            <span class="badge badge-success">{{ t('home.providers.supported') }}</span>
          </div>
          <!-- GPT - Supported -->
          <div class="flex items-center gap-2.5 rounded-full border border-black/[0.06] bg-white/85 px-4 py-2 shadow-card">
            <div class="flex h-7 w-7 items-center justify-center rounded-full bg-[#1D1D1F]">
              <span class="text-xs font-bold text-white">G</span>
            </div>
            <span class="text-sm font-semibold text-[#1D1D1F]">GPT</span>
            <span class="badge badge-success">{{ t('home.providers.supported') }}</span>
          </div>
          <!-- Gemini - Supported -->
          <div class="flex items-center gap-2.5 rounded-full border border-black/[0.06] bg-white/85 px-4 py-2 shadow-card">
            <div class="flex h-7 w-7 items-center justify-center rounded-full bg-[#1D1D1F]">
              <span class="text-xs font-bold text-white">G</span>
            </div>
            <span class="text-sm font-semibold text-[#1D1D1F]">{{ t('home.providers.gemini') }}</span>
            <span class="badge badge-success">{{ t('home.providers.supported') }}</span>
          </div>
          <!-- Antigravity - Supported -->
          <div class="flex items-center gap-2.5 rounded-full border border-black/[0.06] bg-white/85 px-4 py-2 shadow-card">
            <div class="flex h-7 w-7 items-center justify-center rounded-full bg-[#1D1D1F]">
              <span class="text-xs font-bold text-white">A</span>
            </div>
            <span class="text-sm font-semibold text-[#1D1D1F]">{{ t('home.providers.antigravity') }}</span>
            <span class="badge badge-success">{{ t('home.providers.supported') }}</span>
          </div>
          <!-- More - Coming Soon -->
          <div class="flex items-center gap-2.5 rounded-full border border-black/[0.06] bg-[#F5F5F7] px-4 py-2 opacity-75">
            <div class="flex h-7 w-7 items-center justify-center rounded-full bg-[#8E8E93]">
              <span class="text-xs font-bold text-white">+</span>
            </div>
            <span class="text-sm font-medium text-[#6E6E73]">{{ t('home.providers.more') }}</span>
            <span class="badge badge-gray">{{ t('home.providers.soon') }}</span>
          </div>
        </div>
      </div>
    </main>

    <!-- Footer -->
    <footer class="relative z-10 border-t border-black/[0.08] bg-[#F5F5F7]/70 px-6 py-8">
      <div
        class="mx-auto flex max-w-6xl flex-col items-center justify-center gap-4 text-center sm:flex-row sm:text-left"
      >
        <p class="text-sm text-[#6E6E73]">
          &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
        </p>
        <div class="flex items-center gap-4">
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="text-sm text-[#6E6E73] transition-colors hover:text-[#1D1D1F]"
          >
            {{ t('home.docs') }}
          </a>
          <a
            :href="githubUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="text-sm text-[#6E6E73] transition-colors hover:text-[#1D1D1F]"
          >
            GitHub
          </a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()

// Site settings - directly from appStore (already initialized from injected config)
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'AI API Gateway Platform')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))

// Check if homeContent is a URL (for iframe display)
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

// GitHub URL
const githubUrl = 'https://github.com/Wei-Shaw/sub2api'

// Auth state
const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true,
)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value),
)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const userInitial = computed(() => {
  const user = authStore.user
  if (!user || !user.email) return ''
  return user.email.charAt(0).toUpperCase()
})

// Current year for footer
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  // Check auth state
  authStore.checkAuth()

  // Ensure public settings are loaded (will use cache if already loaded from injected config)
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
/* macOS 26 Tahoe Liquid Glass Hero Atmosphere */
.home-spark-glow {
  background:
    radial-gradient(54% 48% at 14% 10%, rgba(114, 194, 255, 0.36), transparent 68%),
    radial-gradient(48% 46% at 86% 12%, rgba(154, 178, 255, 0.30), transparent 66%),
    radial-gradient(44% 46% at 72% 84%, rgba(103, 224, 238, 0.24), transparent 70%),
    linear-gradient(180deg, #eaf1fb 0%, #f2f6fc 50%, #ebf2fa 100%);
}

/* Terminal Container */
.terminal-container {
  position: relative;
  display: inline-block;
}

/* Terminal Window */
.terminal-window {
  width: min(420px, 100%);
  background: #1d1d1f;
  border-radius: 16px;
  box-shadow:
    0 20px 50px -12px rgba(0, 0, 0, 0.24),
    0 0 0 1px rgba(0, 0, 0, 0.08);
  overflow: hidden;
  transition: transform 0.28s cubic-bezier(0.25, 1, 0.5, 1);
}

@media (hover: hover) and (pointer: fine) {
  .terminal-window:hover {
    transform: translateY(-4px);
  }
}

/* Terminal Header */
.terminal-header {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.05);
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.terminal-buttons {
  display: flex;
  gap: 8px;
}

.terminal-buttons span {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.btn-close {
  background: #ef4444;
}
.btn-minimize {
  background: #eab308;
}
.btn-maximize {
  background: #22c55e;
}

.terminal-title {
  flex: 1;
  text-align: center;
  font-size: 12px;
  font-family: ui-monospace, monospace;
  color: #64748b;
  margin-right: 52px;
}

/* Terminal Body */
.terminal-body {
  padding: 20px 24px;
  font-family: ui-monospace, 'Fira Code', monospace;
  font-size: 14px;
  line-height: 2;
}

.code-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  opacity: 0;
  animation: line-appear 0.5s ease forwards;
}

.line-1 {
  animation-delay: 0.3s;
}
.line-2 {
  animation-delay: 1s;
}
.line-3 {
  animation-delay: 1.8s;
}
.line-4 {
  animation-delay: 2.5s;
}

@keyframes line-appear {
  from {
    opacity: 0;
    transform: translateY(5px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.code-prompt {
  color: #22c55e;
  font-weight: bold;
}
.code-cmd {
  color: #38bdf8;
}
.code-flag {
  color: #a78bfa;
}
.code-url {
  color: #64d2ff;
}
.code-comment {
  color: #64748b;
  font-style: italic;
}
.code-success {
  color: #22c55e;
  background: rgba(34, 197, 94, 0.15);
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 600;
}
.code-response {
  color: #fbbf24;
}

/* Blinking Cursor */
.cursor {
  display: inline-block;
  width: 8px;
  height: 16px;
  background: #22c55e;
  animation: blink 1s step-end infinite;
}

@keyframes blink {
  0%,
  50% {
    opacity: 1;
  }
  51%,
  100% {
    opacity: 0;
  }
}
</style>
