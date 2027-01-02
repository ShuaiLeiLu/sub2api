<template>
  <section class="space-y-3 pb-4">
    <!-- Status patrol broadcast bar -->
    <div
      class="card flex items-center gap-3 rounded-[18px] px-4 py-3"
    >
      <span
        class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full"
        :class="
          overallStatus === 'operational'
            ? 'bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300'
            : 'bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300'
        "
      >
        <span
          class="h-2.5 w-2.5 rounded-full"
          :class="overallDotClass"
        ></span>
      </span>
      <p class="text-xs font-medium text-gray-700 dark:text-gray-200 sm:text-sm">
        {{ t(`channelStatus.broadcast.${overallStatus}`) }}
      </p>
    </div>

    <!-- Window selector + overall chip + refresh controls -->
    <div class="flex flex-wrap items-center justify-end gap-2.5">
      <div
        role="tablist"
        class="tabs inline-flex text-xs"
      >
        <button
          v-for="opt in windowOptions"
          :key="opt.value"
          type="button"
          role="tab"
          :aria-selected="window === opt.value"
          class="tab rounded-full px-3 py-1 text-xs"
          :class="window === opt.value ? 'tab-active' : ''"
          @click="emit('update:window', opt.value)"
        >
          {{ opt.label }}
        </button>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition-colors"
        :class="
          sortByAvailability
            ? 'border-primary-300 bg-primary-50 text-primary-700 dark:border-primary-500/50 dark:bg-primary-500/15 dark:text-primary-300'
            : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
        "
        :aria-pressed="sortByAvailability"
        :title="sortByAvailability ? t('channelStatus.defaultOrder') : t('channelStatus.sortBy24h')"
        @click="emit('update:sortByAvailability', !sortByAvailability)"
      >
        <Icon :name="sortByAvailability ? 'arrowDown' : 'sort'" size="sm" />
        {{ t('channelStatus.sortBy24h') }}
      </button>

      <span
        class="inline-flex items-center rounded-full px-2.5 py-1 text-xs font-semibold tracking-wider uppercase"
        :class="overallChipClass"
      >
        <span
          class="mr-1.5 h-1.5 w-1.5 rounded-full"
          :class="overallDotClass"
        ></span>
        {{ overallLabel }}
      </span>

      <button
        type="button"
        class="flex h-8 w-8 items-center justify-center rounded-lg text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 disabled:opacity-50 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-gray-200"
        :disabled="loading"
        :title="t('common.refresh')"
        @click="emit('refresh')"
      >
        <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
      </button>

      <AutoRefreshButton
        v-if="autoRefresh"
        :enabled="autoRefresh.enabled.value"
        :interval-seconds="autoRefresh.intervalSeconds.value"
        :countdown="autoRefresh.countdown.value"
        :intervals="autoRefresh.intervals"
        @update:enabled="autoRefresh.setEnabled"
        @update:interval="autoRefresh.setInterval"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import AutoRefreshButton from '@/components/common/AutoRefreshButton.vue'
export type MonitorWindow = '7d' | '15d' | '30d'
export type OverallStatus = 'operational' | 'degraded'

const props = defineProps<{
  overallStatus: OverallStatus
  intervalSeconds: number
  window: MonitorWindow
  sortByAvailability: boolean
  loading: boolean
  autoRefresh?: {
    enabled: { value: boolean }
    intervalSeconds: { value: number }
    countdown: { value: number }
    intervals: readonly number[]
    setEnabled: (v: boolean) => void
    setInterval: (v: number) => void
  }
}>()

const emit = defineEmits<{
  (e: 'update:sortByAvailability', value: boolean): void
  (e: 'update:window', value: MonitorWindow): void
  (e: 'refresh'): void
}>()

const { t } = useI18n()

const windowOptions = computed<{ value: MonitorWindow; label: string }[]>(() => [
  { value: '7d', label: t('channelStatus.windowTab.7d') },
  { value: '15d', label: t('channelStatus.windowTab.15d') },
  { value: '30d', label: t('channelStatus.windowTab.30d') },
])

const overallLabel = computed(() => t(`channelStatus.overall.${props.overallStatus}`))

const overallChipClass = computed(() => {
  switch (props.overallStatus) {
    case 'operational':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
    case 'degraded':
    default:
      return 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-300'
  }
})

const overallDotClass = computed(() => {
  switch (props.overallStatus) {
    case 'operational':
      return 'bg-emerald-500 animate-pulse'
    case 'degraded':
    default:
      return 'bg-amber-500 animate-pulse'
  }
})
</script>
