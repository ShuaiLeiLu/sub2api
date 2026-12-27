<template>
  <div class="space-y-6">
    <!-- Loading skeleton -->
    <div
      v-if="loading && items.length === 0"
      class="grid grid-cols-1 gap-4 lg:grid-cols-2"
    >
      <div
        v-for="i in 4"
        :key="i"
        class="min-h-[240px] animate-pulse rounded-2xl border border-gray-200/80 bg-white/80 p-5 dark:border-dark-700/70 dark:bg-dark-800/60"
      >
        <div class="flex items-start gap-3">
          <div class="h-10 w-10 rounded-xl bg-gray-200 dark:bg-dark-700"></div>
          <div class="flex-1 space-y-2">
            <div class="h-4 w-2/3 rounded bg-gray-200 dark:bg-dark-700"></div>
            <div class="h-3 w-1/2 rounded bg-gray-200 dark:bg-dark-700"></div>
          </div>
          <div class="h-6 w-14 rounded-full bg-gray-200 dark:bg-dark-700"></div>
        </div>
        <div class="mt-4 grid grid-cols-3 gap-2.5">
          <div class="h-16 rounded-xl bg-gray-100 dark:bg-dark-900/40"></div>
          <div class="h-16 rounded-xl bg-gray-100 dark:bg-dark-900/40"></div>
          <div class="h-16 rounded-xl bg-gray-100 dark:bg-dark-900/40"></div>
        </div>
        <div class="mt-5 h-6 w-full rounded bg-gray-100 dark:bg-dark-900/40"></div>
      </div>
    </div>

    <!-- Empty state -->
    <EmptyState
      v-else-if="items.length === 0"
      :title="t('channelStatus.empty.title')"
      :description="t('channelStatus.empty.description')"
    />

    <template v-else>
      <!-- Model Family filter pills (All + per-provider with healthy/total counts) -->
      <div
        role="group"
        :aria-label="t('channelStatus.familyFilterAria')"
        class="flex flex-wrap items-center gap-2"
      >
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-full px-3.5 py-1.5 text-xs font-semibold transition-all"
          :class="
            selectedProvider === 'all'
              ? 'bg-indigo-50 text-indigo-700 ring-1 ring-indigo-200 dark:bg-indigo-500/20 dark:text-indigo-200 dark:ring-indigo-400/40'
              : 'border border-gray-200/80 bg-white text-gray-700 hover:border-gray-300 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300'
          "
          @click="selectedProvider = 'all'"
        >
          <span>{{ t('channelStatus.allFamilies') }}</span>
          <span
            class="rounded-full px-1.5 py-0.5 text-[10px] font-semibold tabular-nums"
            :class="
              selectedProvider === 'all'
                ? 'bg-indigo-100/90 text-indigo-700 dark:bg-indigo-500/30 dark:text-indigo-200'
                : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-gray-400'
            "
          >
            {{ totalHealthy }}/{{ items.length }}
          </span>
        </button>

        <button
          v-for="group in providerGroups"
          :key="group.provider"
          type="button"
          class="inline-flex items-center gap-2 rounded-full px-3.5 py-1.5 text-xs font-semibold transition-all"
          :class="
            selectedProvider === group.provider
              ? 'bg-indigo-50 text-indigo-700 ring-1 ring-indigo-200 dark:bg-indigo-500/20 dark:text-indigo-200 dark:ring-indigo-400/40'
              : 'border border-gray-200/80 bg-white text-gray-700 hover:border-gray-300 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300'
          "
          @click="selectedProvider = group.provider"
        >
          <ProviderIcon :provider="group.provider" :size="14" class="opacity-80" />
          <span>{{ providerLabel(group.provider) }}</span>
          <span
            class="rounded-full px-1.5 py-0.5 text-[10px] font-semibold tabular-nums"
            :class="
              selectedProvider === group.provider
                ? 'bg-indigo-100/90 text-indigo-700 dark:bg-indigo-500/30 dark:text-indigo-200'
                : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-gray-400'
            "
          >
            {{ group.healthy }}/{{ group.items.length }}
          </span>
        </button>
      </div>

      <!-- Provider-grouped 2-column card sections -->
      <section
        v-for="group in visibleGroups"
        :key="group.provider"
        :aria-label="providerLabel(group.provider)"
        class="space-y-3"
      >
        <h2 class="flex items-center gap-2 text-sm font-bold text-gray-900 dark:text-white">
          <ProviderIcon :provider="group.provider" :size="16" class="text-gray-700 dark:text-gray-200" />
          <span>{{ providerLabel(group.provider) }}</span>
        </h2>

        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <MonitorCard
            v-for="item in group.items"
            :key="item.id"
            :item="item"
            :window="window"
            :availability-value="resolveAvailability(item)"
            :cache-rate-value="resolveCacheRate(item)"
            :countdown-seconds="countdownSeconds"
            @click="emit('cardClick', item)"
            @iq-click="(rec, mon) => emit('iqClick', rec, mon)"
          />
        </div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  UserMonitorDetail,
  UserMonitorIQRecord,
  UserMonitorView,
} from '@/api/channelMonitor'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { STATUS_OPERATIONAL } from '@/constants/channelMonitor'
import EmptyState from '@/components/common/EmptyState.vue'
import MonitorCard from './MonitorCard.vue'
import ProviderIcon from './ProviderIcon.vue'

const PROVIDER_ORDER = [
  'openai',
  'deepseek',
  'zhipu',
  'kimi',
  'minimax',
  'grok',
  'gemini',
  'anthropic',
  'antigravity',
  'opencode_go',
  'ollama_cloud',
]

const props = defineProps<{
  items: UserMonitorView[]
  window: '7d' | '15d' | '30d'
  countdownSeconds: number
  loading: boolean
  detailCache: Record<number, UserMonitorDetail>
}>()

const emit = defineEmits<{
  (e: 'cardClick', item: UserMonitorView): void
  (e: 'iqClick', record: UserMonitorIQRecord, item: UserMonitorView): void
}>()

const { t } = useI18n()
const { providerLabel } = useChannelMonitorFormat()
const selectedProvider = ref<string>('all')

interface ProviderGroup {
  provider: string
  items: UserMonitorView[]
  healthy: number
}

const providerGroups = computed<ProviderGroup[]>(() => {
  const map = new Map<string, UserMonitorView[]>()
  for (const item of props.items) {
    const key = item.provider || 'other'
    const list = map.get(key)
    if (list) list.push(item)
    else map.set(key, [item])
  }
  const rank = (p: string) => {
    const idx = PROVIDER_ORDER.indexOf(p)
    return idx === -1 ? PROVIDER_ORDER.length : idx
  }
  return [...map.entries()]
    .sort(([a], [b]) => rank(a) - rank(b) || a.localeCompare(b))
    .map(([provider, items]) => ({
      provider,
      items,
      healthy: items.filter((it) => it.primary_status === STATUS_OPERATIONAL).length,
    }))
})

const totalHealthy = computed(() =>
  props.items.filter((it) => it.primary_status === STATUS_OPERATIONAL).length
)

watch(providerGroups, (groups) => {
  if (
    selectedProvider.value !== 'all' &&
    !groups.some((g) => g.provider === selectedProvider.value)
  ) {
    selectedProvider.value = 'all'
  }
})

const visibleGroups = computed(() => {
  if (selectedProvider.value === 'all') return providerGroups.value
  return providerGroups.value.filter((g) => g.provider === selectedProvider.value)
})

function resolveAvailability(item: UserMonitorView): number | null {
  if (props.window === '7d') {
    return item.availability_7d ?? null
  }
  const detail = props.detailCache[item.id]
  if (detail) {
    const primary = detail.models.find((m) => m.model === item.primary_model)
    if (primary) {
      return props.window === '15d' ? primary.availability_15d ?? null : primary.availability_30d ?? null
    }
  }
  if (props.window === '15d') return item.availability_15d ?? null
  return item.availability_30d ?? null
}

function resolveCacheRate(item: UserMonitorView): number | null {
  const detail = props.detailCache[item.id]
  if (props.window === '15d') {
    return detail?.cache_rate_15d ?? item.cache_rate_15d ?? null
  }
  if (props.window === '30d') {
    return detail?.cache_rate_30d ?? item.cache_rate_30d ?? null
  }
  return detail?.cache_rate_7d ?? item.cache_rate_7d ?? null
}
</script>
