<template>
  <section class="space-y-5">
    <div class="card p-5">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div class="flex items-center gap-3">
            <h2 class="text-base font-bold text-[#1D1D1F]">
              {{ t('groupMonitor.plaza.title') }}
            </h2>
            <label class="inline-flex cursor-pointer items-center gap-2 text-xs text-[#6E6E73]">
              <input
                type="checkbox"
                class="h-4 w-4 accent-primary-600"
                :checked="state.plaza.enabled"
                :disabled="busy.toggle"
                @change="toggleAuto(($event.target as HTMLInputElement).checked)"
              />
              <span>{{ t('groupMonitor.plaza.autoSyncLabel') }}</span>
            </label>
          </div>
          <p class="mt-1.5 text-xs text-[#6E6E73]">
            {{ t('groupMonitor.plaza.description') }}
          </p>
          <p class="mt-1 text-xs text-[#8E8E93] tabular-nums">
            {{
              t('groupMonitor.plaza.lastSynced', {
                time: state.plaza.synced
                  ? formatBeijingTime(state.plaza.synced, true)
                  : t('groupMonitor.plaza.neverSynced'),
              })
            }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="busy.run || state.plaza.running"
            @click="handlePlaza(true)"
          >
            {{ t('groupMonitor.actions.previewDiff') }}
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="busy.run || state.plaza.running"
            @click="handlePlaza(false)"
          >
            {{
              busy.run || state.plaza.running
                ? t('groupMonitor.actions.syncing')
                : t('groupMonitor.actions.syncNow')
            }}
          </button>
        </div>
      </div>

      <div
        v-if="state.plaza.report?.errors?.length"
        class="mt-4 rounded-2xl bg-red-50 p-3 text-xs text-red-700 dark:bg-red-900/20 dark:text-red-300"
      >
        {{ state.plaza.report.errors.join('；') }}
      </div>

      <div v-if="state.plaza.report" class="mt-4 text-xs text-gray-500 dark:text-gray-400">
        {{
          state.plaza.report.dry_run
            ? t('groupMonitor.plaza.modeDryRun')
            : state.plaza.report.scheduled
              ? t('groupMonitor.plaza.modeScheduled')
              : t('groupMonitor.plaza.modeManual')
        }}
        · {{ formatBeijingTime(state.plaza.report.time, true) }} ·
        <span v-if="!state.plaza.report.dry_run">
          {{ t('groupMonitor.plaza.summaryUpdated', { count: state.plaza.report.synced_channels }) }} ·
        </span>
        <span v-if="state.plaza.report.created_channels">
          {{
            state.plaza.report.dry_run
              ? t('groupMonitor.plaza.summaryCreatedDryRun', { count: state.plaza.report.created_channels })
              : t('groupMonitor.plaza.summaryCreated', { count: state.plaza.report.created_channels })
          }}
          ·
        </span>
        {{
          t('groupMonitor.plaza.summaryModels', {
            added: state.plaza.report.added_models,
            removed: state.plaza.report.removed_models,
          })
        }}
      </div>

      <div v-if="state.plaza.report" class="mt-4 overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
          <thead>
            <tr class="text-left text-xs text-gray-500 dark:text-gray-400">
              <th class="py-2.5 pr-3">{{ t('groupMonitor.plaza.columns.channelGroups') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.plaza.columns.modelCount') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.plaza.columns.delta') }}</th>
              <th class="py-2.5 pl-3 text-right">{{ t('groupMonitor.plaza.columns.status') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-700/70">
            <tr
              v-for="(ch, idx) in state.plaza.report.channels"
              :key="idx"
              class="cursor-pointer hover:bg-gray-50/70 dark:hover:bg-dark-700/40"
              @click="detail = ch"
            >
              <td class="py-3 pr-3">
                <div class="font-medium text-gray-900 dark:text-white">
                  {{ ch.name || t('groupMonitor.plaza.channelFallbackName', { id: ch.id }) }}
                </div>
                <div class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                  {{
                    ch.groups.map((g) => `${shortGroupName(g.name)} (${sourceLabel(g.source)})`).join('、') ||
                    t('groupMonitor.plaza.noActiveGroups')
                  }}
                </div>
              </td>
              <td class="whitespace-nowrap px-3 py-3 text-xs text-gray-700 dark:text-gray-300">
                {{
                  ch.existing !== ch.final_count
                    ? t('groupMonitor.plaza.modelCountChange', { from: ch.existing, to: ch.final_count })
                    : t('groupMonitor.plaza.modelCount', { count: ch.final_count })
                }}
              </td>
              <td class="whitespace-nowrap px-3 py-3 text-xs font-medium text-gray-900 dark:text-white">
                {{ plazaDeltaText(ch, t('groupMonitor.plaza.noDelta')) }}
              </td>
              <td class="whitespace-nowrap py-3 pl-3 text-right text-xs">
                <span
                  class="inline-flex rounded-full px-2.5 py-0.5 font-medium"
                  :class="plazaStatusClass(ch, state.plaza.report.dry_run)"
                >
                  {{ statusLabel(ch, state.plaza.report.dry_run) }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="py-12 text-center text-sm text-gray-400">
        {{ t('groupMonitor.plaza.empty') }}
      </div>

      <div
        v-if="state.plaza.report?.unbound_groups?.length"
        class="mt-4 border-t border-gray-100 pt-4 text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400"
      >
        <div class="font-semibold text-gray-700 dark:text-gray-200">
          {{ t('groupMonitor.plaza.skippedTitle') }}
        </div>
        <p class="mt-1">
          {{
            state.plaza.report.unbound_groups
              .map((g) => `${shortGroupName(g.name)} (${g.platform}${g.reason ? ' · ' + g.reason : ''})`)
              .join('、')
          }}
        </p>
      </div>
    </div>

    <BaseDialog
      :show="Boolean(detail && state.plaza.report)"
      :title="detail ? detail.name || t('groupMonitor.plaza.channelFallbackName', { id: detail.id }) : ''"
      width="normal"
      :close-on-click-outside="true"
      @close="detail = null"
    >
      <div v-if="detail && state.plaza.report" class="space-y-4">
        <div class="space-y-1 text-xs text-gray-600 dark:text-gray-300">
          <div v-for="g in detail.groups" :key="g.id" class="flex justify-between gap-2">
            <span>{{ shortGroupName(g.name) }}</span>
            <span class="text-gray-400">
              {{ g.platform }} · {{ sourceLabel(g.source) }} ·
              {{ t('groupMonitor.plaza.modelCount', { count: g.count }) }}
            </span>
          </div>
          <p v-if="detail.error" class="text-red-600 dark:text-red-400">{{ detail.error }}</p>
        </div>

        <div v-if="detail.added.length">
          <div class="text-xs font-semibold text-gray-800 dark:text-gray-200">
            {{
              state.plaza.report.dry_run
                ? t('groupMonitor.plaza.detailAddedDryRun', { count: detail.added.length })
                : t('groupMonitor.plaza.detailAdded', { count: detail.added.length })
            }}
          </div>
          <pre
            class="mt-1.5 max-h-40 overflow-auto rounded-2xl bg-gray-50 p-3 text-xs text-gray-700 dark:bg-dark-900 dark:text-gray-300"
          >{{ detail.added.map((m) => `${m.platform} · ${m.model}`).join('\n') }}</pre>
        </div>

        <div v-if="detail.removed.length">
          <div class="text-xs font-semibold text-gray-800 dark:text-gray-200">
            {{
              state.plaza.report.dry_run
                ? t('groupMonitor.plaza.detailRemovedDryRun', { count: detail.removed.length })
                : t('groupMonitor.plaza.detailRemoved', { count: detail.removed.length })
            }}
          </div>
          <pre
            class="mt-1.5 max-h-40 overflow-auto rounded-2xl bg-gray-50 p-3 text-xs text-gray-700 dark:bg-dark-900 dark:text-gray-300"
          >{{ detail.removed.map((m) => `${m.platform} · ${m.model}`).join('\n') }}</pre>
        </div>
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
  type GroupMonitorPlazaChannelSync,
  type GroupMonitorState,
} from '@/api/admin/groupMonitor'
import {
  extractErrMessage,
  formatBeijingTime,
  plazaDeltaText,
  plazaStatusClass,
  shortGroupName,
} from './utils'

defineProps<{
  state: GroupMonitorState
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const detail = ref<GroupMonitorPlazaChannelSync | null>(null)
const busy = reactive({
  run: false,
  toggle: false,
})

function sourceLabel(src: string): string {
  if (src === 'key' || src === 'accounts' || src === 'error') {
    return t(`groupMonitor.plaza.sources.${src}`)
  }
  return src
}

function statusLabel(ch: GroupMonitorPlazaChannelSync, dryRun: boolean): string {
  if (ch.error) return t('groupMonitor.plaza.status.error')
  if (ch.action === 'skip') return t('groupMonitor.plaza.status.skip')
  if (ch.action === 'unchanged') return t('groupMonitor.plaza.status.unchanged')
  if (dryRun) {
    if (ch.action === 'split') return t('groupMonitor.plaza.status.splitDryRun')
    if (ch.action === 'create') return t('groupMonitor.plaza.status.createDryRun')
    return t('groupMonitor.plaza.status.updateDryRun')
  }
  if (ch.action === 'split') return t('groupMonitor.plaza.status.splitDone')
  if (ch.action === 'create') return t('groupMonitor.plaza.status.createDone')
  return t('groupMonitor.plaza.status.updateDone')
}

async function handlePlaza(dryRun: boolean) {
  busy.run = true
  try {
    const r = dryRun ? await groupMonitorAPI.plazaPreview() : await groupMonitorAPI.plazaSync()
    emit('refresh')
    appStore.showSuccess(
      dryRun
        ? t('groupMonitor.toasts.plazaPreviewDone', {
            added: r.added_models,
            removed: r.removed_models,
            created: r.created_channels,
          })
        : r.synced_channels
          ? t('groupMonitor.toasts.plazaSyncDone', {
              channels: r.synced_channels,
              added: r.added_models,
              removed: r.removed_models,
            })
          : t('groupMonitor.toasts.plazaUpToDate'),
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
    await groupMonitorAPI.savePlazaSettings(enabled)
    emit('refresh')
    appStore.showSuccess(
      enabled ? t('groupMonitor.toasts.plazaAutoEnabled') : t('groupMonitor.toasts.plazaAutoDisabled'),
    )
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
    emit('refresh')
  } finally {
    busy.toggle = false
  }
}
</script>
