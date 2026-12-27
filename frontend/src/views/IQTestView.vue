<template>
  <!-- Authenticated dashboard mode -->
  <AppLayout v-if="useAppLayout">
    <div class="w-full min-w-0 space-y-6 pb-10">
      <header class="card p-5 sm:p-6">
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div class="min-w-0">
            <h1 class="flex items-center gap-2.5 text-xl font-bold tracking-tight text-[#1D1D1F] sm:text-2xl">
              <span class="module-tile module-tile-md bg-[#5E5CE6]">
                <Icon name="beaker" size="sm" class="text-white" />
              </span>
              {{ t('iqTest.title') }}
            </h1>
            <p class="mt-1.5 text-xs leading-relaxed text-[#6E6E73] sm:text-sm">
              {{ t('iqTest.subtitle') }}
            </p>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <span class="inline-flex items-center gap-1.5 rounded-full bg-[#30D158]/12 px-2.5 py-0.5 text-[11px] font-semibold text-[#1C7F35]">
                <span class="h-1.5 w-1.5 rounded-full bg-[#30D158]"></span>
                {{ t('iqTest.badges.directGateway') }}
              </span>
              <span class="rounded-full bg-[#5E5CE6]/10 px-2.5 py-0.5 text-[11px] font-semibold text-[#5E5CE6]">
                {{ t('iqTest.badges.liveDiscovery') }}
              </span>
              <span class="rounded-full bg-black/[0.05] px-2.5 py-0.5 text-[11px] font-medium text-[#6E6E73]">
                {{ t('iqTest.badges.zeroPreset') }}
              </span>
            </div>
          </div>

          <!-- Apple Segmented Control -->
          <div class="inline-flex shrink-0 rounded-2xl bg-black/[0.06] p-1" role="tablist">
            <button
              type="button"
              role="tab"
              :aria-selected="activeTab === 'lab'"
              class="rounded-xl px-4 py-2 text-xs font-semibold transition-all sm:text-sm"
              :class="
                activeTab === 'lab'
                  ? 'bg-white text-[#1D1D1F] shadow-sm'
                  : 'text-[#6E6E73] hover:text-[#1D1D1F]'
              "
              @click="setTab('lab')"
            >
              {{ t('iqTest.tabs.lab') }}
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="activeTab === 'scheduled'"
              class="rounded-xl px-4 py-2 text-xs font-semibold transition-all sm:text-sm"
              :class="
                activeTab === 'scheduled'
                  ? 'bg-white text-[#1D1D1F] shadow-sm'
                  : 'text-[#6E6E73] hover:text-[#1D1D1F]'
              "
              @click="setTab('scheduled')"
            >
              {{ t('iqTest.tabs.scheduled') }}
            </button>
          </div>
        </div>
      </header>

      <IQTestLabPanel
        v-show="activeTab === 'lab'"
        :questions="questions"
        :questions-loading="questionsLoading"
      />
      <IQTestScheduledPanel v-if="activeTab === 'scheduled'" />
    </div>
  </AppLayout>

  <!-- Standalone public mode (unauthenticated or ?standalone=1) -->
  <div v-else class="safe-bottom min-h-[100dvh] bg-[#F2F2F7]">
    <header class="glass safe-top sticky top-0 z-30 border-b border-black/[0.08]">
      <div class="mx-auto flex max-w-7xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
        <RouterLink to="/home" class="flex min-w-0 items-center gap-2.5">
          <span class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-[10px] bg-white shadow-card">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="truncate text-base font-semibold tracking-tight text-[#1D1D1F]">
            {{ siteName }}
          </span>
        </RouterLink>

        <div class="flex shrink-0 items-center gap-2">
          <LocaleSwitcher />
          <RouterLink
            to="/home"
            class="hidden h-9 items-center rounded-full px-3 text-sm font-medium text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F] sm:inline-flex"
          >
            {{ t('iqTest.nav.backToHome') }}
          </RouterLink>
          <RouterLink
            v-if="showModelPlaza"
            to="/model-plaza"
            class="hidden h-9 items-center rounded-full px-3 text-sm font-medium text-[#6E6E73] transition-colors hover:bg-black/[0.06] hover:text-[#1D1D1F] md:inline-flex"
          >
            {{ t('iqTest.nav.modelPlaza') }}
          </RouterLink>
          <RouterLink
            v-if="isAuthenticated"
            :to="dashboardPath"
            class="btn btn-primary btn-sm px-4 text-sm"
          >
            {{ t('iqTest.nav.backToDashboard') }}
          </RouterLink>
          <RouterLink
            v-else
            :to="{ path: '/login', query: { redirect: '/iq-tests' } }"
            class="btn btn-primary btn-sm px-4 text-sm"
          >
            {{ t('iqTest.nav.login') }}
          </RouterLink>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-7xl space-y-6 px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
      <header class="card p-5 sm:p-6">
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div class="min-w-0">
            <h1 class="flex items-center gap-2.5 text-xl font-bold tracking-tight text-[#1D1D1F] sm:text-2xl">
              <span class="module-tile module-tile-md bg-[#5E5CE6]">
                <Icon name="beaker" size="sm" class="text-white" />
              </span>
              {{ t('iqTest.title') }}
            </h1>
            <p class="mt-1.5 text-xs leading-relaxed text-[#6E6E73] sm:text-sm">
              {{ t('iqTest.subtitle') }}
            </p>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <span class="inline-flex items-center gap-1.5 rounded-full bg-[#30D158]/12 px-2.5 py-0.5 text-[11px] font-semibold text-[#1C7F35]">
                <span class="h-1.5 w-1.5 rounded-full bg-[#30D158]"></span>
                {{ t('iqTest.badges.directGateway') }}
              </span>
              <span class="rounded-full bg-[#5E5CE6]/10 px-2.5 py-0.5 text-[11px] font-semibold text-[#5E5CE6]">
                {{ t('iqTest.badges.liveDiscovery') }}
              </span>
              <span class="rounded-full bg-black/[0.05] px-2.5 py-0.5 text-[11px] font-medium text-[#6E6E73]">
                {{ t('iqTest.badges.zeroPreset') }}
              </span>
            </div>
          </div>

          <div class="inline-flex shrink-0 rounded-2xl bg-black/[0.06] p-1" role="tablist">
            <button
              type="button"
              role="tab"
              :aria-selected="activeTab === 'lab'"
              class="rounded-xl px-4 py-2 text-xs font-semibold transition-all sm:text-sm"
              :class="
                activeTab === 'lab'
                  ? 'bg-white text-[#1D1D1F] shadow-sm'
                  : 'text-[#6E6E73] hover:text-[#1D1D1F]'
              "
              @click="setTab('lab')"
            >
              {{ t('iqTest.tabs.lab') }}
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="activeTab === 'scheduled'"
              class="rounded-xl px-4 py-2 text-xs font-semibold transition-all sm:text-sm"
              :class="
                activeTab === 'scheduled'
                  ? 'bg-white text-[#1D1D1F] shadow-sm'
                  : 'text-[#6E6E73] hover:text-[#1D1D1F]'
              "
              @click="setTab('scheduled')"
            >
              {{ t('iqTest.tabs.scheduled') }}
            </button>
          </div>
        </div>
      </header>

      <IQTestLabPanel
        v-show="activeTab === 'lab'"
        :questions="questions"
        :questions-loading="questionsLoading"
      />
      <IQTestScheduledPanel v-if="activeTab === 'scheduled'" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import IQTestLabPanel from '@/components/iqTest/IQTestLabPanel.vue'
import IQTestScheduledPanel from '@/components/iqTest/IQTestScheduledPanel.vue'
import { getIQTestQuestions, type IQTestQuestion } from '@/api/iqTest'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { sanitizeUrl } from '@/utils/url'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const isAuthenticated = computed(() => authStore.isAuthenticated)
const useAppLayout = computed(
  () => isAuthenticated.value && route.query.standalone !== '1'
)
const dashboardPath = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || '', { allowRelative: true, allowDataUrl: true })
)
const showModelPlaza = computed(() => settings.value?.model_plaza_enabled !== false)

const activeTab = ref<'lab' | 'scheduled'>(
  route.query.tab === 'scheduled' ? 'scheduled' : 'lab'
)

const questions = ref<IQTestQuestion[]>([])
const questionsLoading = ref(true)

watch(
  () => route.query.tab,
  (tab) => {
    if (tab === 'scheduled' || tab === 'lab') {
      activeTab.value = tab
    }
  }
)

function setTab(tab: 'lab' | 'scheduled') {
  activeTab.value = tab
  void router.replace({ query: { ...route.query, tab } })
}

onMounted(async () => {
  void appStore.fetchPublicSettings()
  try {
    questions.value = await getIQTestQuestions()
  } catch {
    questions.value = []
  } finally {
    questionsLoading.value = false
  }
})
</script>
