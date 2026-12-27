<template>
  <section class="space-y-5">
    <div class="card p-5">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div class="flex items-center gap-3">
            <h2 class="text-base font-bold text-[#1D1D1F] dark:text-white">
              {{ t('groupMonitor.probeSync.title') }}
            </h2>
            <label class="inline-flex cursor-pointer items-center gap-2 text-xs text-[#6E6E73] dark:text-gray-400">
              <input
                type="checkbox"
                class="h-4 w-4 accent-primary-600"
                :checked="state.probe_sync.enabled"
                :disabled="busy.toggle"
                @change="toggleAuto(($event.target as HTMLInputElement).checked)"
              />
              <span>{{ t('groupMonitor.probeSync.autoSyncLabel') }}</span>
            </label>
          </div>
          <p class="mt-1.5 text-xs text-[#6E6E73] dark:text-gray-400">
            {{ t('groupMonitor.probeSync.description') }}
          </p>
          <p class="mt-1 text-xs text-[#8E8E93] tabular-nums">
            {{
              t('groupMonitor.probeSync.lastSynced', {
                time: state.probe_sync.synced
                  ? formatBeijingTime(state.probe_sync.synced, true)
                  : t('groupMonitor.probeSync.neverSynced'),
              })
            }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="busy.run || state.probe_sync.running"
            @click="handleProbeSync(true)"
          >
            {{ t('groupMonitor.actions.previewDiff') }}
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="busy.run || state.probe_sync.running"
            @click="handleProbeSync(false)"
          >
            {{
              busy.run || state.probe_sync.running
                ? t('groupMonitor.actions.syncing')
                : t('groupMonitor.actions.syncNow')
            }}
          </button>
        </div>
      </div>

      <div
        v-if="state.probe_sync.report?.errors?.length"
        class="mt-4 rounded-2xl bg-red-50 p-3 text-xs text-red-700 dark:bg-red-900/20 dark:text-red-300"
      >
        {{ state.probe_sync.report.errors.join('；') }}
      </div>

      <div v-if="state.probe_sync.report" class="mt-4 text-xs text-gray-500 dark:text-gray-400">
        {{
          state.probe_sync.report.dry_run
            ? t('groupMonitor.plaza.modeDryRun')
            : state.probe_sync.report.scheduled
              ? t('groupMonitor.plaza.modeScheduled')
              : t('groupMonitor.plaza.modeManual')
        }}
        · {{ formatBeijingTime(state.probe_sync.report.time, true) }} ·
        {{
          t('groupMonitor.probeSync.summaryLine', {
            created: state.probe_sync.report.created_count,
            updated: state.probe_sync.report.updated_count,
            deleted: state.probe_sync.report.deleted_count,
            unchanged: state.probe_sync.report.unchanged_count,
          })
        }}
      </div>

      <div v-if="state.probe_sync.report" class="mt-4 overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
          <thead>
            <tr class="text-left text-xs text-gray-500 dark:text-gray-400">
              <th class="py-2.5 pr-3">{{ t('groupMonitor.probeSync.columns.groupMonitor') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.probeSync.columns.model') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.probeSync.columns.locks') }}</th>
              <th class="py-2.5 pl-3 text-right">{{ t('groupMonitor.probeSync.columns.status') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-700/70">
            <tr
              v-for="(item, idx) in state.probe_sync.report.items"
              :key="idx"
              class="cursor-pointer hover:bg-gray-50/70 dark:hover:bg-dark-700/40"
              @click="detail = item"
            >
              <td class="py-3 pr-3">
                <div class="font-medium text-gray-900 dark:text-white">
                  {{ shortGroupName(item.monitor_name || item.group_name) }}
                </div>
                <div class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                  {{ item.provider || item.platform }} · {{ sourceLabel(item.source) }}
                </div>
              </td>
              <td class="whitespace-nowrap px-3 py-3 font-mono text-xs text-gray-700 dark:text-gray-300">
                <template v-if="item.prev_model && item.model && item.prev_model !== item.model">
                  <span class="text-gray-400 line-through">{{ item.prev_model }}</span>
                  <span class="mx-1 text-gray-400">→</span>
                  <span class="font-semibold text-gray-900 dark:text-white">{{ item.model }}</span>
                </template>
                <template v-else>
                  {{ item.model || '—' }}
                </template>
              </td>
              <td class="px-3 py-3">
                <div v-if="item.locked_fields?.length" class="flex flex-wrap gap-1">
                  <span
                    v-for="field in item.locked_fields"
                    :key="field"
                    class="inline-flex rounded-md bg-amber-50 px-1.5 py-0.5 text-[11px] font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                  >
                    {{ lockFieldLabel(field) }}
                  </span>
                </div>
                <span v-else class="text-xs text-gray-400">{{ t('groupMonitor.probeSync.noLocks') }}</span>
              </td>
              <td class="whitespace-nowrap py-3 pl-3 text-right text-xs">
                <span
                  class="inline-flex rounded-full px-2.5 py-0.5 font-medium"
                  :class="actionBadgeClass(item)"
                >
                  {{ actionLabel(item, state.probe_sync.report.dry_run) }}
                </span>
              </td>
            </tr>
            <tr v-if="!state.probe_sync.report.items.length">
              <td colspan="4" class="py-8 text-center text-xs text-gray-400">
                {{ t('groupMonitor.probeSync.empty') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="py-12 text-center text-sm text-gray-400">
        {{ t('groupMonitor.probeSync.empty') }}
      </div>

      <div
        v-if="state.probe_sync.report?.skipped_groups?.length"
        class="mt-4 border-t border-gray-100 pt-4 text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400"
      >
        <div class="font-semibold text-gray-700 dark:text-gray-200">
          {{ t('groupMonitor.probeSync.skippedTitle') }}
        </div>
        <p class="mt-1">
          {{
            state.probe_sync.report.skipped_groups
              .map((g) => `${shortGroupName(g.group_name)} (${g.platform}${g.reason ? ' · ' + g.reason : ''})`)
              .join('、')
          }}
        </p>
      </div>
    </div>

    <BaseDialog
      :show="Boolean(detail && state.probe_sync.report)"
      :title="detail ? shortGroupName(detail.monitor_name || detail.group_name) : ''"
      width="normal"
      :close-on-click-outside="true"
      @close="detail = null"
    >
      <div v-if="detail && state.probe_sync.report" class="space-y-3 text-xs text-gray-600 dark:text-gray-300">
        <div class="grid grid-cols-2 gap-2 rounded-2xl bg-gray-50 p-3 dark:bg-dark-900">
          <div>
            <span class="text-gray-400">{{ t('groupMonitor.probeSync.detailGroup') }}：</span>
            <span class="font-medium text-gray-900 dark:text-white">{{ detail.group_name }} (#{{ detail.group_id }})</span>
          </div>
          <div>
            <span class="text-gray-400">{{ t('groupMonitor.probeSync.detailProvider') }}：</span>
            <span class="font-medium text-gray-900 dark:text-white">{{ detail.provider || detail.platform }}</span>
          </div>
          <div>
            <span class="text-gray-400">{{ t('groupMonitor.probeSync.detailModel') }}：</span>
            <span class="font-mono text-gray-900 dark:text-white">{{ detail.model || '—' }}</span>
          </div>
          <div>
            <span class="text-gray-400">{{ t('groupMonitor.probeSync.detailSource') }}：</span>
            <span>{{ sourceLabel(detail.source) }}</span>
          </div>
        </div>

        <div v-if="detail.changed?.length">
          <div class="font-semibold text-gray-800 dark:text-gray-200">{{ t('groupMonitor.probeSync.detailChanged') }}</div>
          <div class="mt-1 flex flex-wrap gap-1.5">
            <span
              v-for="field in detail.changed"
              :key="field"
              class="rounded-md bg-blue-50 px-2 py-0.5 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300"
            >
              {{ lockFieldLabel(field) }}
            </span>
          </div>
        </div>

        <div v-if="detail.locked_fields?.length">
          <div class="font-semibold text-gray-800 dark:text-gray-200">{{ t('groupMonitor.probeSync.detailLocked') }}</div>
          <div class="mt-1 flex flex-wrap gap-1.5">
            <span
              v-for="field in detail.locked_fields"
              :key="field"
              class="rounded-md bg-amber-50 px-2 py-0.5 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
            >
              {{ lockFieldLabel(field) }}
            </span>
          </div>
        </div>

        <p v-if="detail.error" class="rounded-xl bg-red-50 p-2.5 text-red-600 dark:bg-red-900/20 dark:text-red-400">
          {{ detail.error }}
        </p>
      </div>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import {
  groupMonitorAPI,
  type GroupMonitorProbeSyncItem,
  type GroupMonitorState,
} from '@/api/admin/groupMonitor'
import { extractErrMessage, formatBeijingTime, shortGroupName } from './utils'

defineProps<{
  state: GroupMonitorState
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

const { t, te } = useI18n()
const appStore = useAppStore()
const detail = ref<GroupMonitorProbeSyncItem | null>(null)
const busy = reactive({
  run: false,
  toggle: false,
})

function sourceLabel(src: string): string {
  const key = `groupMonitor.probeSync.sources.${src}`
  return te(key) ? t(key) : src
}

function lockFieldLabel(field: string): string {
  const key = `groupMonitor.probeSync.fields.${field}`
  return te(key) ? t(key) : field
}

function actionLabel(item: GroupMonitorProbeSyncItem, dryRun: boolean): string {
  if (item.error) return t('groupMonitor.probeSync.status.error')
  if (item.action === 'unchanged') return t('groupMonitor.probeSync.status.unchanged')
  if (dryRun) {
    if (item.action === 'create') return t('groupMonitor.probeSync.status.createDryRun')
    if (item.action === 'delete') return t('groupMonitor.probeSync.status.deleteDryRun')
    return t('groupMonitor.probeSync.status.updateDryRun')
  }
  if (item.action === 'create') return t('groupMonitor.probeSync.status.createDone')
  if (item.action === 'delete') return t('groupMonitor.probeSync.status.deleteDone')
  return t('groupMonitor.probeSync.status.updateDone')
}

function actionBadgeClass(item: GroupMonitorProbeSyncItem): string {
  if (item.error) return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
  if (item.action === 'delete') return 'bg-rose-100 text-rose-700 dark:bg-rose-900/30 dark:text-rose-300'
  if (item.action === 'create') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  if (item.action === 'update') return 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300'
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
}

async function handleProbeSync(dryRun: boolean) {
  busy.run = true
  try {
    const r = dryRun ? await groupMonitorAPI.probeSyncPreview() : await groupMonitorAPI.probeSyncRun()
    emit('refresh')
    appStore.showSuccess(
      dryRun
        ? t('groupMonitor.toasts.probeSyncPreviewDone', {
            created: r.created_count,
            updated: r.updated_count,
            deleted: r.deleted_count,
          })
        : r.created_count + r.updated_count + r.deleted_count > 0
          ? t('groupMonitor.toasts.probeSyncDone', {
              created: r.created_count,
              updated: r.updated_count,
              deleted: r.deleted_count,
            })
          : t('groupMonitor.toasts.probeSyncUpToDate'),
    )
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    busy.run = false
  }
}

async function toggleAuto(enabled: boolean) {
  busy.toggle = true
  try {
    await groupMonitorAPI.saveProbeSyncSettings(enabled)
    emit('refresh')
    appStore.showSuccess(
      enabled ? t('groupMonitor.toasts.probeSyncAutoEnabled') : t('groupMonitor.toasts.probeSyncAutoDisabled'),
    )
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
    emit('refresh')
  } finally {
    busy.toggle = false
  }
}
</script>
