<template>
  <div class="space-y-6">
    <!-- Top Bar: Period Selector & Refresh -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex rounded-xl bg-black/[0.06] p-1">
        <button
          v-for="opt in periodOptions"
          :key="opt.days"
          type="button"
          class="rounded-lg px-3 py-1.5 text-xs font-semibold transition-all"
          :class="
            days === opt.days
              ? 'bg-white text-[#1D1D1F] shadow-sm'
              : 'text-[#6E6E73] hover:text-[#1D1D1F]'
          "
          :disabled="loading"
          @click="changeDays(opt.days)"
        >
          {{ t(opt.labelKey) }}
        </button>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="loading"
          @click="loadScheduled()"
        >
          {{ loading ? t('iqTest.scheduled.refreshing') : t('iqTest.scheduled.refresh') }}
        </button>
      </div>
    </div>

    <!-- KPI Summary Row -->
    <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
      <div class="card p-4">
        <p class="text-xs font-medium text-[#6E6E73]">
          {{ t('iqTest.scheduled.kpi.activeGroups') }}
        </p>
        <p class="mt-1.5 font-mono text-2xl font-bold tabular-nums text-[#1D1D1F]">
          {{ data?.summary.active_groups ?? 0 }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-[#6E6E73]">
          {{ t('iqTest.scheduled.kpi.overallPassRate') }}
        </p>
        <p
          class="mt-1.5 font-mono text-2xl font-bold tabular-nums"
          :class="passRateTextClass(data?.summary.overall_pass_rate ?? null)"
        >
          {{ formatPassRate(data?.summary.overall_pass_rate ?? null) }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-[#6E6E73]">
          {{ t('iqTest.scheduled.kpi.totalChecks') }}
        </p>
        <p class="mt-1.5 font-mono text-2xl font-bold tabular-nums text-[#1D1D1F]">
          {{ data?.summary.total_checks ?? 0 }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-[#6E6E73]">
          {{ t('iqTest.scheduled.kpi.avgLatency') }}
        </p>
        <p class="mt-1.5 font-mono text-2xl font-bold tabular-nums text-[#1D1D1F]">
          {{ formatDuration(data?.summary.avg_ms ?? 0) }}
        </p>
      </div>
    </div>

    <!-- Scheduled Puzzle Reference Disclosure -->
    <details v-if="data?.question" class="card p-4">
      <summary class="cursor-pointer select-none text-xs font-semibold text-[#5E5CE6]">
        {{ t('iqTest.scheduled.viewQuestion') }}
      </summary>
      <pre
        class="mt-3 overflow-auto whitespace-pre-wrap rounded-xl bg-[#F2F2F7] p-3.5 font-mono text-xs leading-relaxed text-[#1D1D1F]"
      >{{ data.question }}</pre>
    </details>

    <!-- Loading Skeleton -->
    <div v-if="loading && !data" class="space-y-4">
      <div v-for="i in 3" :key="i" class="skeleton h-40 w-full rounded-2xl"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="!data || data.groups.length === 0" class="card py-14 text-center">
      <h3 class="text-base font-semibold text-[#1D1D1F]">
        {{ t('iqTest.scheduled.emptyTitle') }}
      </h3>
      <p class="mx-auto mt-1.5 max-w-md text-xs leading-relaxed text-[#6E6E73]">
        {{ t('iqTest.scheduled.emptyDesc') }}
      </p>
    </div>

    <!-- Per-Group Cards with Interactive Status Heatmap -->
    <div v-else class="space-y-4">
      <article v-for="group in data.groups" :key="group.group_id" class="card p-5 sm:p-6">
        <!-- Group Header -->
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <h3 class="text-base font-semibold tracking-tight text-[#1D1D1F]">
                {{ group.group_name }}
              </h3>
              <span
                class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-semibold"
                :class="statusBadgeClass(group.latest_status)"
              >
                <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass(group.latest_status)"></span>
                {{ statusLabel(group.latest_status) }}
              </span>
            </div>
            <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-[#6E6E73]">
              <span v-if="group.model" class="font-mono text-[#1D1D1F]">{{ group.model }}</span>
              <span v-if="group.api">{{ group.api }}</span>
              <span v-if="group.effort && group.effort !== 'auto'">effort: {{ group.effort }}</span>
              <span v-if="group.interval_minutes > 0">
                {{ t('iqTest.scheduled.groupMeta.interval', { minutes: group.interval_minutes }) }}
              </span>
              <span>
                {{
                  t('iqTest.scheduled.groupMeta.checksCount', {
                    ok: group.correct_count,
                    wrong: group.wrong_count,
                    err: group.incomplete_count
                  })
                }}
              </span>
            </div>
          </div>

          <!-- Right Summary Stats -->
          <div class="flex shrink-0 items-center gap-4 text-right">
            <div>
              <div class="text-[11px] text-[#6E6E73]">{{ t('iqTest.scheduled.groupMeta.passRate') }}</div>
              <div
                class="font-mono text-lg font-bold tabular-nums"
                :class="passRateTextClass(group.pass_rate)"
              >
                {{ formatPassRate(group.pass_rate) }}
              </div>
            </div>
            <div>
              <div class="text-[11px] text-[#6E6E73]">{{ t('iqTest.scheduled.groupMeta.medianMs') }}</div>
              <div class="font-mono text-sm font-semibold tabular-nums text-[#1D1D1F]">
                {{ formatDuration(group.median_ms || group.avg_ms) }}
              </div>
            </div>
          </div>
        </div>

        <!-- Chronological Heatmap Strip (oldest -> newest left to right) -->
        <div v-if="group.records.length > 0" class="mt-4">
          <div class="flex items-center gap-1 overflow-x-auto pb-1">
            <button
              v-for="rec in chronologicalRecords(group.records)"
              :key="rec.id"
              type="button"
              class="h-7 min-w-[10px] flex-1 rounded-[5px] transition-all hover:scale-y-110 focus:outline-none"
              :class="[
                heatmapBarClass(rec.status),
                selectedRecordByGroup[group.group_id]?.id === rec.id
                  ? 'ring-2 ring-[#1D1D1F] ring-offset-1'
                  : ''
              ]"
              :title="`${formatTime(rec.time)} · ${statusLabel(rec.status)} · ${formatDuration(rec.ms)}`"
              @click="selectRecord(group.group_id, rec)"
            ></button>
          </div>
          <p class="mt-1 text-[11px] text-[#8E8E93]">
            {{ t('iqTest.scheduled.heatmapHint') }}
          </p>

          <!-- Selected Heatmap Bar Detail Pill -->
          <div
            v-if="selectedRecordByGroup[group.group_id]"
            class="mt-3 flex flex-wrap items-center justify-between gap-2 rounded-xl bg-[#F2F2F7] px-3.5 py-2.5 text-xs"
          >
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
              <span class="font-semibold text-[#1D1D1F]">
                {{ formatTime(selectedRecordByGroup[group.group_id]!.time) }}
              </span>
              <span class="font-mono text-[#6E6E73]">
                {{ selectedRecordByGroup[group.group_id]!.model }}
              </span>
              <span>
                {{ t('iqTest.scheduled.table.expected') }}:
                <strong class="font-mono text-[#1D1D1F]">
                  {{ selectedRecordByGroup[group.group_id]!.expected_answer }}
                </strong>
              </span>
              <span>
                {{ t('iqTest.scheduled.table.answer') }}:
                <strong class="font-mono text-[#1D1D1F]">
                  {{ selectedRecordByGroup[group.group_id]!.answer || '—' }}
                </strong>
              </span>
            </div>
            <div class="flex items-center gap-2.5">
              <span class="font-mono tabular-nums text-[#6E6E73]">
                {{ formatDuration(selectedRecordByGroup[group.group_id]!.ms) }}
              </span>
              <span
                class="rounded-full px-2 py-0.5 text-[11px] font-semibold"
                :class="statusBadgeClass(selectedRecordByGroup[group.group_id]!.status)"
              >
                {{ statusLabel(selectedRecordByGroup[group.group_id]!.status) }}
              </span>
            </div>
          </div>

          <!-- Toggle Detailed Records Table -->
          <div class="mt-3 border-t border-black/[0.06] pt-3">
            <button
              type="button"
              class="text-xs font-medium text-[#006CD9] hover:opacity-75"
              @click="toggleExpand(group.group_id)"
            >
              {{
                expandedGroups[group.group_id]
                  ? t('iqTest.scheduled.collapseRecords')
                  : t('iqTest.scheduled.toggleRecords', { count: group.records.length })
              }}
            </button>

            <div v-if="expandedGroups[group.group_id]" class="mt-3 overflow-x-auto">
              <table class="w-full min-w-[520px] text-left text-xs">
                <thead>
                  <tr class="border-b border-black/[0.08] text-[11px] font-semibold text-[#6E6E73]">
                    <th class="py-2 pr-3">{{ t('iqTest.scheduled.table.time') }}</th>
                    <th class="py-2 pr-3">{{ t('iqTest.scheduled.table.model') }}</th>
                    <th class="py-2 pr-3">{{ t('iqTest.scheduled.table.expected') }}</th>
                    <th class="py-2 pr-3">{{ t('iqTest.scheduled.table.answer') }}</th>
                    <th class="py-2 pr-3">{{ t('iqTest.scheduled.table.result') }}</th>
                    <th class="py-2 text-right">{{ t('iqTest.scheduled.table.latency') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-black/[0.06]">
                  <tr v-for="rec in group.records" :key="rec.id" class="hover:bg-[#F2F2F7]/60">
                    <td class="whitespace-nowrap py-2 pr-3 tabular-nums text-[#1D1D1F]">
                      {{ formatTime(rec.time) }}
                    </td>
                    <td class="py-2 pr-3 font-mono text-[#6E6E73]">{{ rec.model }}</td>
                    <td class="py-2 pr-3 font-mono tabular-nums text-[#1D1D1F]">
                      {{ rec.expected_answer }}
                    </td>
                    <td class="max-w-[200px] truncate py-2 pr-3 font-mono text-[#1D1D1F]" :title="rec.answer">
                      {{ rec.answer || '—' }}
                    </td>
                    <td class="py-2 pr-3">
                      <span
                        class="inline-flex rounded-full px-2 py-0.5 text-[10px] font-semibold"
                        :class="statusBadgeClass(rec.status)"
                      >
                        {{ statusLabel(rec.status) }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[#6E6E73]">
                      {{ formatDuration(rec.ms) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getScheduledIQTests,
  type IQTestScheduledRecord,
  type IQTestScheduledResponse
} from '@/api/iqTest'

const { t } = useI18n()

const periodOptions: Array<{ days: 1 | 7 | 30; labelKey: string }> = [
  { days: 1, labelKey: 'iqTest.scheduled.periods.day1' },
  { days: 7, labelKey: 'iqTest.scheduled.periods.day7' },
  { days: 30, labelKey: 'iqTest.scheduled.periods.day30' }
]

const days = ref<1 | 7 | 30>(1)
const loading = ref(false)
const data = ref<IQTestScheduledResponse | null>(null)
const expandedGroups = reactive<Record<number, boolean>>({})
const selectedRecordByGroup = reactive<Record<number, IQTestScheduledRecord | undefined>>({})

onMounted(() => {
  void loadScheduled()
})

function changeDays(nextDays: 1 | 7 | 30) {
  if (days.value === nextDays) return
  days.value = nextDays
  void loadScheduled()
}

async function loadScheduled() {
  loading.value = true
  try {
    const res = await getScheduledIQTests(days.value)
    data.value = res
    for (const g of res.groups) {
      if (g.records.length > 0 && !selectedRecordByGroup[g.group_id]) {
        selectedRecordByGroup[g.group_id] = g.records[0]
      }
    }
  } catch {
    // keep existing snapshot if refresh fails
  } finally {
    loading.value = false
  }
}

function chronologicalRecords(records: IQTestScheduledRecord[]): IQTestScheduledRecord[] {
  return [...records].reverse()
}

function selectRecord(groupId: number, rec: IQTestScheduledRecord) {
  selectedRecordByGroup[groupId] = rec
}

function toggleExpand(groupId: number) {
  expandedGroups[groupId] = !expandedGroups[groupId]
}

function formatPassRate(rate: number | null): string {
  if (rate === null || rate === undefined) return '—'
  return `${rate.toFixed(1)}%`
}

function passRateTextClass(rate: number | null): string {
  if (rate === null || rate === undefined) return 'text-[#6E6E73]'
  if (rate >= 95) return 'text-[#1C7F35]'
  if (rate >= 75) return 'text-[#9E6000]'
  return 'text-[#DD0C00]'
}

function formatDuration(ms: number): string {
  if (!ms || ms <= 0) return '—'
  if (ms < 1000) return `${ms} ms`
  return `${(ms / 1000).toFixed(2)} s`
}

function formatTime(unixSec: number): string {
  if (!unixSec) return '—'
  const d = new Date(unixSec * 1000)
  return d.toLocaleString(undefined, {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function statusLabel(status: string): string {
  if (status === 'ok') return t('iqTest.scheduled.status.ok')
  if (status === 'degraded') return t('iqTest.scheduled.status.degraded')
  if (status === 'error') return t('iqTest.scheduled.status.error')
  return t('iqTest.scheduled.status.idle')
}

function statusBadgeClass(status: string): string {
  if (status === 'ok') return 'bg-[#30D158]/15 text-[#1C7F35]'
  if (status === 'degraded') return 'bg-[#FF453A]/15 text-[#DD0C00]'
  if (status === 'error') return 'bg-[#FF9F0A]/18 text-[#9E6000]'
  return 'bg-black/[0.06] text-[#6E6E73]'
}

function statusDotClass(status: string): string {
  if (status === 'ok') return 'bg-[#30D158]'
  if (status === 'degraded') return 'bg-[#FF453A]'
  if (status === 'error') return 'bg-[#FF9F0A]'
  return 'bg-[#8E8E93]'
}

function heatmapBarClass(status: string): string {
  if (status === 'ok') return 'bg-[#30D158]'
  if (status === 'degraded') return 'bg-[#FF453A]'
  return 'bg-[#FF9F0A]'
}
</script>
