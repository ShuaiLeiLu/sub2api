<template>
  <article
    class="card card-hover group flex w-full flex-col overflow-hidden rounded-[20px]"
  >
    <!-- Clickable main probe body -->
    <button
      type="button"
      class="flex w-full flex-1 flex-col p-5 text-left focus:outline-none"
      @click="emit('click')"
    >
      <!-- Header: icon + name/badges + status pill -->
      <div class="flex items-start gap-3">
        <span
          class="module-tile h-10 w-10 rounded-[13px]"
          :class="providerTileClass"
        >
          <ProviderIcon :provider="item.provider" :size="20" />
        </span>

        <div class="min-w-0 flex-1">
          <div class="truncate text-[15px] font-bold text-[#141C2B]">
            {{ item.name }}
          </div>
          <div class="mt-1 flex flex-wrap items-center gap-1.5">
            <span
              class="inline-flex flex-shrink-0 items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium"
              :class="providerPillClass"
            >
              {{ providerLabel(item.provider) }}
            </span>
            <span
              class="inline-flex max-w-[200px] items-center truncate rounded-md border border-white/80 bg-white/65 px-1.5 py-0.5 font-mono text-[11px] font-medium text-[#334155]"
            >
              {{ formatMonitorModel(item.primary_model) }}
            </span>
            <span
              v-if="rateMultiplierText"
              class="inline-flex flex-shrink-0 items-center rounded-md bg-[#0071E3]/[0.09] px-1.5 py-0.5 text-[11px] font-medium text-[#0066CC]"
            >
              {{ rateMultiplierText }}
            </span>
            <span
              v-if="extraModelsCountLabel"
              class="inline-flex flex-shrink-0 items-center rounded-md bg-white/60 px-1.5 py-0.5 text-[10px] font-medium text-[#536075]"
            >
              {{ extraModelsCountLabel }}
            </span>
          </div>
        </div>

        <span
          class="flex-shrink-0 rounded-full px-2.5 py-0.5 text-xs font-semibold"
          :class="cardStatusBadgeClass"
        >
          {{ statusLabel(item.primary_status) }}
        </span>
      </div>

      <!-- 3-Column KPI Strip: Dialog Latency · Availability · Cache Ratio -->
      <dl class="mt-4 grid grid-cols-3 gap-2.5">
        <div
          class="rounded-[14px] border border-white/80 bg-white/55 px-3 py-2.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.9)]"
        >
          <dt class="truncate text-[11px] font-medium text-[#536075]">
            {{ t('monitorCommon.dialogLatency') }}
          </dt>
          <dd class="mt-1 flex items-baseline gap-1 font-bold text-[#141C2B] tabular-nums">
            <span class="text-base sm:text-lg">{{ formatLatency(item.primary_latency_ms) }}</span>
            <span
              v-if="item.primary_latency_ms != null"
              class="text-[11px] font-medium text-[#64748B]"
            >ms</span>
          </dd>
        </div>

        <div
          class="rounded-[14px] border border-white/80 bg-white/55 px-3 py-2.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.9)]"
        >
          <dt class="truncate text-[11px] font-medium text-[#536075]">
            {{ availabilityLabel }}
          </dt>
          <dd
            class="mt-1 text-base font-bold tabular-nums sm:text-lg"
            :class="availabilityColorClass"
          >
            {{ formattedAvailability }}
          </dd>
          <div
            v-if="item.availability_24h !== undefined"
            class="mt-0.5 flex flex-wrap items-baseline gap-1 text-[11px] text-[#536075]"
          >
            <span>{{ t('channelStatus.last24h') }}</span>
            <span class="font-semibold tabular-nums text-[#141C2B]">
              {{ formatPercent(item.availability_24h) }}
            </span>
          </div>
        </div>

        <div
          class="rounded-[14px] border border-white/80 bg-white/55 px-3 py-2.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.9)]"
        >
          <dt class="truncate text-[11px] font-medium text-[#536075]">
            {{ t('monitorCommon.cacheRatio') }}
          </dt>
          <dd class="mt-1 text-base font-bold text-[#141C2B] tabular-nums sm:text-lg">
            {{ formattedCacheRate }}
          </dd>
        </div>
      </dl>

      <!-- Quota snapshot (only when quota mode & system switch enabled) -->
      <MonitorQuotaView v-if="quotaVisible" :snapshot="item.latest_quota" class="mt-3" />

      <!-- 60-point probe timeline -->
      <MonitorTimeline
        :buckets="item.timeline"
        :ping-latency-ms="item.primary_ping_latency_ms"
        :countdown-seconds="countdownSeconds"
      />
    </button>

    <!-- Embedded 24h Candy-Puzzle IQ Trajectory (matches ai.lcodex.cc/monitor) -->
    <div
      v-if="item.iq_test"
      class="border-t border-white/75 bg-white/35 px-5 py-3.5"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <h3 class="text-xs font-bold text-gray-800 dark:text-gray-100">
            {{ t('channelStatus.iq.title') }}
          </h3>
          <span
            class="rounded-md bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-500 dark:bg-dark-700 dark:text-gray-400"
          >
            {{ t('channelStatus.iq.intervalHours', { hours: iqIntervalHours }) }}
          </span>
        </div>

        <button
          v-if="item.iq_test.latest"
          type="button"
          class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-semibold transition-opacity hover:opacity-85"
          :class="iqLatestBadgeClass(item.iq_test.latest.status)"
          @click.stop="emit('iqClick', item.iq_test.latest, item)"
        >
          {{
            t('channelStatus.iq.latestBadge', {
              answer: item.iq_test.latest.status === 'incomplete' ? '—' : item.iq_test.latest.answer,
              status: t(`channelStatus.iq.status.${item.iq_test.latest.status}`),
            })
          }}
        </button>
        <span
          v-else
          class="inline-flex items-center rounded-full bg-gray-100 px-2.5 py-0.5 text-[11px] font-medium text-gray-500 dark:bg-dark-700 dark:text-gray-400"
        >
          {{ t('channelStatus.iq.latestEmpty') }}
        </span>
      </div>

      <!-- 5-state legend -->
      <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-[10px] text-gray-500 dark:text-gray-400">
        <span class="inline-flex items-center gap-1">
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
          {{ t('channelStatus.iq.status.full') }}
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="h-1.5 w-1.5 rounded-full bg-yellow-400"></span>
          {{ t('channelStatus.iq.status.fluctuating') }}
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="h-1.5 w-1.5 rounded-full bg-amber-500"></span>
          {{ t('channelStatus.iq.status.deviated') }}
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="h-1.5 w-1.5 rounded-full bg-rose-500"></span>
          {{ t('channelStatus.iq.status.incomplete') }}
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="h-1.5 w-1.5 rounded-full bg-gray-300 dark:bg-dark-600"></span>
          {{ t('channelStatus.iq.status.pending') }}
        </span>
      </div>

      <!-- 24 hourly slot tiles -->
      <div class="mt-2 grid grid-cols-[repeat(24,minmax(0,1fr))] gap-[3px]">
        <button
          v-for="(slot, idx) in item.iq_test.slots"
          :key="slot.hour_start || idx"
          type="button"
          class="h-6 rounded-[4px] transition-transform"
          :class="[
            iqSlotTileClass(slot.status),
            slot.record ? 'cursor-pointer hover:scale-y-110' : 'cursor-default',
          ]"
          :disabled="!slot.record"
          :title="iqSlotTitle(slot)"
          @click.stop="slot.record && emit('iqClick', slot.record, item)"
        />
      </div>

      <!-- Footer: 24h 轨迹 · 查看最新推理原文 › · 当前 -->
      <div class="mt-1.5 flex items-center justify-between text-[10px] text-gray-400 dark:text-gray-500">
        <span>{{ t('channelStatus.iq.trajectory24h') }}</span>
        <button
          v-if="item.iq_test.latest"
          type="button"
          class="font-medium text-[#0066CC] transition-colors hover:text-[#005BB5] hover:underline"
          @click.stop="emit('iqClick', item.iq_test.latest, item)"
        >
          {{ t('channelStatus.iq.viewLatestReasoning') }} ›
        </button>
        <span>{{ t('channelStatus.iq.current') }}</span>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  UserMonitorIQRecord,
  UserMonitorIQSlot,
  UserMonitorIQSlotStatus,
  UserMonitorView,
} from '@/api/channelMonitor'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { isChannelMonitorQuotaVisible } from '@/utils/featureFlags'
import { STATUS_DEGRADED, STATUS_ERROR, STATUS_FAILED, STATUS_OPERATIONAL } from '@/constants/channelMonitor'
import ProviderIcon from './ProviderIcon.vue'
import MonitorTimeline from './MonitorTimeline.vue'
import MonitorQuotaView from '@/components/common/MonitorQuotaView.vue'

const props = withDefaults(defineProps<{
  item: UserMonitorView
  window: '7d' | '15d' | '30d'
  availabilityValue: number | null
  cacheRateValue?: number | null
  countdownSeconds: number
}>(), {
  cacheRateValue: null,
})

const emit = defineEmits<{
  (e: 'click'): void
  (e: 'iqClick', record: UserMonitorIQRecord, item: UserMonitorView): void
}>()

const { t } = useI18n()
const {
  statusLabel,
  providerLabel,
  formatLatency,
  formatPercent,
  formatMonitorModel,
} = useChannelMonitorFormat()

const PROVIDER_TILE_FAMILY: Record<string, string> = {
  openai: 'module-tile-emerald',
  deepseek: 'module-tile-sky',
  gemini: 'module-tile-blue',
  anthropic: 'module-tile-amber',
  opencode_go: 'module-tile-amber',
  zhipu: 'module-tile-indigo',
  antigravity: 'module-tile-indigo',
  kimi: 'module-tile-indigo',
  minimax: 'module-tile-sky',
  grok: 'module-tile-blue',
  ollama_cloud: 'module-tile-blue',
}

const PROVIDER_PILL_FAMILY: Record<string, string> = {
  openai: 'bg-emerald-500/[0.10] text-emerald-700',
  deepseek: 'bg-sky-500/[0.11] text-sky-700',
  gemini: 'bg-[#0071E3]/[0.10] text-[#0066CC]',
  anthropic: 'bg-amber-500/[0.11] text-amber-800',
  opencode_go: 'bg-amber-500/[0.11] text-amber-800',
  zhipu: 'bg-indigo-500/[0.10] text-indigo-700',
  antigravity: 'bg-indigo-500/[0.10] text-indigo-700',
  kimi: 'bg-indigo-500/[0.10] text-indigo-700',
  minimax: 'bg-sky-500/[0.11] text-sky-700',
  grok: 'bg-slate-500/[0.10] text-slate-700',
  ollama_cloud: 'bg-slate-500/[0.10] text-slate-700',
}

const providerTileClass = computed(() =>
  PROVIDER_TILE_FAMILY[props.item.provider] ?? 'module-tile-blue'
)

const providerPillClass = computed(() =>
  PROVIDER_PILL_FAMILY[props.item.provider] ?? 'bg-[#0071E3]/[0.10] text-[#0066CC]'
)

const quotaVisible = computed(
  () => isChannelMonitorQuotaVisible() && !!props.item.latest_quota
)

const cardStatusBadgeClass = computed(() => {
  switch (props.item.primary_status) {
    case STATUS_OPERATIONAL:
      return 'bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300'
    case STATUS_DEGRADED:
      return 'bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300'
    case STATUS_FAILED:
    case STATUS_ERROR:
      return 'bg-rose-50 text-rose-600 dark:bg-rose-500/15 dark:text-rose-300'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
  }
})

const availabilityLabel = computed(() => {
  const win = t(`channelStatus.windowTab.${props.window}`)
  return `${t('monitorCommon.availabilityPrefix')} · ${win}`
})

const formattedAvailability = computed(() => {
  if (props.availabilityValue == null || Number.isNaN(props.availabilityValue)) return '—'
  return `${props.availabilityValue.toFixed(2)}%`
})

const availabilityColorClass = computed(() => {
  const v = props.availabilityValue
  if (v == null || Number.isNaN(v)) return 'text-gray-400'
  if (v >= 90) return 'text-emerald-600 dark:text-emerald-400'
  if (v >= 60) return 'text-amber-600 dark:text-amber-400'
  return 'text-rose-600 dark:text-rose-400'
})

const resolvedCacheRate = computed<number | null>(() => {
  if (props.cacheRateValue !== null && props.cacheRateValue !== undefined) {
    return props.cacheRateValue
  }
  if (props.window === '15d') return props.item.cache_rate_15d ?? null
  if (props.window === '30d') return props.item.cache_rate_30d ?? null
  return props.item.cache_rate_7d ?? null
})

const formattedCacheRate = computed(() => {
  const v = resolvedCacheRate.value
  if (v == null || Number.isNaN(v)) return '—'
  return `${v.toFixed(1)}%`
})

const rateMultiplierText = computed(() => {
  const r = props.item.rate_multiplier
  if (r == null || Number.isNaN(r) || r <= 0) return ''
  const formatted = Number(r.toFixed(4)).toString()
  return t('monitorCommon.rateMultiplier', { rate: formatted })
})

const extraModelsCountLabel = computed(() => {
  const count = props.item.extra_models?.length ?? 0
  if (count === 0) return undefined
  return t('monitorCommon.extraModelsCount', { n: count })
})

const iqIntervalHours = computed(() => {
  const mins = props.item.iq_test?.interval_minutes ?? 60
  return Math.max(1, Math.round(mins / 60))
})

function iqLatestBadgeClass(status: UserMonitorIQRecord['status']): string {
  if (status === 'full') return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
  if (status === 'deviated') return 'bg-amber-50 text-amber-700 dark:bg-amber-500/15 dark:text-amber-300'
  return 'bg-rose-50 text-rose-700 dark:bg-rose-500/15 dark:text-rose-300'
}

function iqSlotTileClass(status: UserMonitorIQSlotStatus): string {
  switch (status) {
    case 'full':
      return 'bg-emerald-500'
    case 'fluctuating':
      return 'bg-yellow-400'
    case 'deviated':
      return 'bg-amber-500'
    case 'incomplete':
      return 'bg-rose-500'
    case 'pending':
    default:
      return 'bg-gray-200 dark:bg-dark-700'
  }
}

function iqSlotTitle(slot: UserMonitorIQSlot): string {
  const ts = slot.record ? slot.record.time : slot.hour_start
  const timeStr = ts ? new Date(ts * 1000).toLocaleString() : ''
  const label = t(`channelStatus.iq.status.${slot.status}`)
  return timeStr ? `${timeStr} · ${label}` : label
}
</script>
