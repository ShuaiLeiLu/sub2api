<template>
  <BaseDialog
    :show="show"
    :title="dialogTitle"
    width="wide"
    @close="$emit('close')"
  >
    <div v-if="loading" class="py-8 text-center text-sm text-gray-500">
      {{ t('common.loading') }}
    </div>
    <div v-else-if="!detail" class="py-8 text-center text-sm text-gray-500">
      {{ t('channelStatus.detailLoadError') }}
    </div>
    <div v-else class="space-y-5">
      <!-- Top V2 summary card matching ai.lcodex.cc/monitor -->
      <div
        class="rounded-2xl border border-gray-100 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-900/40"
      >
        <div class="grid grid-cols-2 gap-4">
          <div>
            <div class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('channelStatus.detailAvailabilityTitle', { window: windowLabel }) }}
            </div>
            <div
              class="mt-1 text-2xl font-bold tabular-nums"
              :class="availabilityColorClass"
            >
              {{ formattedWindowAvailability }}
            </div>
          </div>
          <div>
            <div class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('channelStatus.detailCacheRateTitle', { window: windowLabel }) }}
            </div>
            <div class="mt-1 text-2xl font-bold text-gray-900 tabular-nums dark:text-white">
              {{ formattedWindowCacheRate }}
            </div>
          </div>
        </div>
        <div class="mt-3 space-y-0.5 text-[11px] leading-relaxed text-gray-400 dark:text-gray-500">
          <div>{{ t('channelStatus.detailV2FormulaTitle') }}</div>
          <div>{{ t('channelStatus.detailV2FormulaExpr') }}</div>
          <div v-if="formattedCutoffTime">
            {{ t('channelStatus.detailCutoffTime', { time: formattedCutoffTime }) }}
          </div>
        </div>
      </div>

      <!-- Multi-window model table -->
      <div class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-gray-200 dark:border-dark-700">
            <tr class="text-xs uppercase tracking-wider text-gray-500 dark:text-gray-400">
              <th class="py-2 pr-3">{{ t('channelStatus.detailColumns.model') }}</th>
              <th class="py-2 pr-3">{{ t('channelStatus.detailColumns.latestStatus') }}</th>
              <th class="py-2 pr-3">{{ t('channelStatus.detailColumns.latestLatency') }}</th>
              <th class="py-2 pr-3">{{ t('channelStatus.detailColumns.availability7d') }}</th>
              <th class="py-2 pr-3">{{ t('channelStatus.detailColumns.availability15d') }}</th>
              <th class="py-2 pr-3">{{ t('channelStatus.detailColumns.availability30d') }}</th>
              <th class="py-2 pr-3">{{ t('channelStatus.detailColumns.avgLatency7d') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="m in detail.models"
              :key="m.model"
              class="border-b border-gray-100 dark:border-dark-800"
            >
              <td class="py-2.5 pr-3 font-medium text-gray-900 dark:text-gray-100">{{ formatMonitorModel(m.model) }}</td>
              <td class="py-2.5 pr-3">
                <span
                  class="inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium"
                  :class="statusBadgeClass(m.latest_status)"
                >
                  {{ statusLabel(m.latest_status) }}
                </span>
              </td>
              <td class="py-2.5 pr-3 tabular-nums text-gray-700 dark:text-gray-300">{{ formatLatency(m.latest_latency_ms) }}</td>
              <td class="py-2.5 pr-3 tabular-nums text-gray-700 dark:text-gray-300">{{ formatPercent(m.availability_7d) }}</td>
              <td class="py-2.5 pr-3 tabular-nums text-gray-700 dark:text-gray-300">{{ formatPercent(m.availability_15d) }}</td>
              <td class="py-2.5 pr-3 tabular-nums text-gray-700 dark:text-gray-300">{{ formatPercent(m.availability_30d) }}</td>
              <td class="py-2.5 pr-3 tabular-nums text-gray-700 dark:text-gray-300">{{ formatLatency(m.avg_latency_7d_ms) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end">
        <button type="button" class="btn btn-secondary" @click="$emit('close')">
          {{ t('channelStatus.closeDetail') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  status as fetchChannelMonitorDetail,
  type UserMonitorDetail,
} from '@/api/channelMonitor'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'

const props = withDefaults(defineProps<{
  show: boolean
  monitorId: number | null
  title: string
  window?: '7d' | '15d' | '30d'
}>(), {
  window: '7d',
})

defineEmits<{
  (e: 'close'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const { statusLabel, statusBadgeClass, formatLatency, formatPercent, formatMonitorModel } = useChannelMonitorFormat()

const detail = ref<UserMonitorDetail | null>(null)
const loading = ref(false)
let requestVersion = 0

const dialogTitle = computed(() => {
  if (!props.title) return t('channelStatus.detailTitle')
  return t('channelStatus.detailTitleWithName', { name: props.title })
})

const windowLabel = computed(() => t(`channelStatus.windowTab.${props.window}`))

const windowAvailability = computed<number | null>(() => {
  if (!detail.value) return null
  if (props.window === '15d') {
    return detail.value.availability_15d ?? detail.value.models?.[0]?.availability_15d ?? null
  }
  if (props.window === '30d') {
    return detail.value.availability_30d ?? detail.value.models?.[0]?.availability_30d ?? null
  }
  return detail.value.availability_7d ?? detail.value.models?.[0]?.availability_7d ?? null
})

const formattedWindowAvailability = computed(() => {
  if (windowAvailability.value == null || Number.isNaN(windowAvailability.value)) return '—'
  return `${windowAvailability.value.toFixed(2)}%`
})

const availabilityColorClass = computed(() => {
  const v = windowAvailability.value
  if (v == null || Number.isNaN(v)) return 'text-gray-400'
  if (v >= 90) return 'text-emerald-600 dark:text-emerald-400'
  if (v >= 60) return 'text-amber-600 dark:text-amber-400'
  return 'text-rose-600 dark:text-rose-400'
})

const windowCacheRate = computed<number | null>(() => {
  if (!detail.value) return null
  if (props.window === '15d') return detail.value.cache_rate_15d ?? null
  if (props.window === '30d') return detail.value.cache_rate_30d ?? null
  return detail.value.cache_rate_7d ?? null
})

const formattedWindowCacheRate = computed(() => {
  if (windowCacheRate.value == null || Number.isNaN(windowCacheRate.value)) return '—'
  return `${windowCacheRate.value.toFixed(1)}%`
})

const formattedCutoffTime = computed(() => {
  const raw = detail.value?.cache_rate_updated_at
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleString()
})

async function load(id: number) {
  const version = ++requestVersion
  detail.value = null
  loading.value = true
  try {
    const result = await fetchChannelMonitorDetail(id)
    if (version === requestVersion) detail.value = result
  } catch (err: unknown) {
    if (version !== requestVersion) return
    appStore.showError(extractApiErrorMessage(err, t('channelStatus.detailLoadError')))
  } finally {
    if (version === requestVersion) loading.value = false
  }
}

watch(
  () => [props.show, props.monitorId] as const,
  ([show, id], _, onCleanup) => {
    onCleanup(() => { requestVersion++ })
    if (!show) {
      detail.value = null
      return
    }
    if (id != null) void load(id)
  },
  { immediate: true },
)
</script>
