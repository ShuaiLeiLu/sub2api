<template>
  <div class="mt-4">
    <div
      class="mb-2 flex flex-wrap items-center justify-between gap-2 text-[11px] font-medium text-gray-400 dark:text-gray-500"
    >
      <span>{{ t('monitorCommon.history60pts', { n: length }) }}</span>
      <span class="tabular-nums">
        <template v-if="pingLatencyMs != null">
          {{ t('monitorCommon.endpointPing') }} {{ Math.round(pingLatencyMs) }} ms ·
        </template>
        {{ t('monitorCommon.nextUpdateIn', { n: countdownSeconds }) }}
      </span>
    </div>

    <div
      v-if="maintenance"
      class="flex h-6 w-full items-center justify-center rounded border border-dashed border-gray-300 text-[10px] tracking-widest text-gray-400 uppercase dark:border-dark-600"
    >
      {{ t('monitorCommon.maintenancePaused') }}
    </div>
    <div v-else class="flex h-6 w-full items-end justify-between gap-[2px]">
      <div
        v-for="(bar, idx) in displayBars"
        :key="idx"
        class="min-w-0 flex-1 max-w-[5px] rounded-full transition-opacity hover:opacity-80"
        :class="bar.colorClass"
        :style="{ height: bar.heightPct + '%' }"
        :title="bar.title"
      ></div>
    </div>

    <div
      class="mt-1.5 flex justify-between text-[10px] font-medium tracking-wider text-gray-400 uppercase dark:text-gray-500"
    >
      <span>{{ t('monitorCommon.past') }}</span>
      <span>{{ t('monitorCommon.now') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorTimelinePoint } from '@/api/channelMonitor'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'

const props = withDefaults(defineProps<{
  buckets?: MonitorTimelinePoint[]
  countdownSeconds: number
  pingLatencyMs?: number | null
  length?: number
  maintenance?: boolean
}>(), {
  buckets: () => [],
  pingLatencyMs: null,
  length: 60,
  maintenance: false,
})

const { t } = useI18n()
const { statusLabel, formatLatency, formatRelativeTime } = useChannelMonitorFormat()

interface Bar {
  colorClass: string
  heightPct: number
  title: string
}

const STATUS_HEIGHT: Record<string, number> = {
  operational: 100,
  degraded: 72,
  failed: 55,
  error: 55,
  empty: 20,
}

const STATUS_COLOR: Record<string, string> = {
  operational: 'bg-emerald-500',
  degraded: 'bg-amber-500',
  failed: 'bg-rose-500',
  error: 'bg-rose-500',
  empty: 'bg-gray-200 dark:bg-dark-600',
}

const displayBars = computed<Bar[]>(() => {
  const real = [...(props.buckets ?? [])]
    .slice(0, props.length)
    .reverse()

  const padCount = Math.max(0, props.length - real.length)
  const bars: Bar[] = []

  for (let i = 0; i < padCount; i += 1) {
    bars.push({
      colorClass: STATUS_COLOR.empty,
      heightPct: STATUS_HEIGHT.empty,
      title: '',
    })
  }

  for (const point of real) {
    const status = point.status as keyof typeof STATUS_HEIGHT
    const colorClass = STATUS_COLOR[status] ?? STATUS_COLOR.empty
    const heightPct = STATUS_HEIGHT[status] ?? STATUS_HEIGHT.empty
    const latency = formatLatency(point.latency_ms)
    const relative = formatRelativeTime(point.checked_at)
    const label = statusLabel(point.status)
    bars.push({
      colorClass,
      heightPct,
      title: `${relative} · ${label} · ${latency}ms`,
    })
  }

  return bars
})
</script>
