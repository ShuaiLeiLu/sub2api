<template>
  <section class="space-y-5">
    <div class="card grid gap-4 p-5 md:grid-cols-4">
      <div class="md:col-span-2">
        <div class="flex items-center gap-2 text-xs text-[#6E6E73]">
          <span>{{ t('groupMonitor.groups.overallRate') }}</span>
          <button
            type="button"
            class="font-medium text-primary-700 hover:underline"
            @click="ruleModalOpen = true"
          >
            {{ t('groupMonitor.actions.checkRules') }}
          </button>
        </div>
        <div class="mt-1 text-4xl font-bold tracking-tight text-[#1D1D1F] tabular-nums">
          {{ formatMonitorRate(state.stats.total, t('groupMonitor.groups.noSamples')) }}
        </div>
        <div class="progress mt-3 h-2">
          <div
            class="h-full rounded-full bg-[#0071E3] transition-all"
            :style="{ width: `${Math.min(100, Math.round((state.stats.total.rate ?? 0) * 100))}%` }"
          />
        </div>
      </div>
      <div class="flex flex-col justify-center rounded-[12px] bg-[#F5F5F7] p-4">
        <span class="text-xs text-[#6E6E73]">
          {{ t('groupMonitor.groups.validAndDegraded') }}
        </span>
        <span class="mt-1 text-2xl font-bold text-[#1D1D1F] tabular-nums">
          {{ state.stats.total.valid }} / {{ state.stats.total.degraded }}
        </span>
      </div>
      <div class="flex flex-col justify-center rounded-[12px] bg-[#F5F5F7] p-4">
        <span class="text-xs text-[#6E6E73]">
          {{ t('groupMonitor.groups.requestErrors') }}
        </span>
        <span class="mt-1 text-2xl font-bold text-[#1D1D1F] tabular-nums">
          {{ state.stats.total.error }}
        </span>
      </div>
    </div>

    <div class="card p-5">
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-for="f in groupFilters"
            :key="f.key"
            type="button"
            class="rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors"
            :class="
              groupFilter === f.key
                ? 'bg-[#1D1D1F] text-white'
                : 'bg-black/[0.06] text-[#6E6E73] hover:bg-black/[0.1] hover:text-[#1D1D1F]'
            "
            @click="groupFilter = f.key"
          >
            {{ t(f.labelKey) }}
          </button>
          <input
            v-model.trim="searchQuery"
            type="search"
            :placeholder="t('groupMonitor.filters.searchPlaceholder')"
            class="input h-9 w-full py-1 text-xs sm:w-44"
          />
        </div>
        <button type="button" class="btn btn-primary btn-sm" @click="openBatchModal">
          {{ t('groupMonitor.actions.batchRun') }}
        </button>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
          <thead>
            <tr class="text-left text-xs text-gray-500 dark:text-gray-400">
              <th class="py-2.5 pr-3">{{ t('groupMonitor.groups.columns.groupModel') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.groups.columns.rate') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.groups.columns.latest') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.groups.columns.answer') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.groups.columns.checkedAt') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.groups.columns.schedule') }}</th>
              <th class="py-2.5 pl-3 text-right">{{ t('groupMonitor.groups.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-700/70">
            <tr
              v-for="g in filteredGroups"
              :key="g.id"
              class="hover:bg-gray-50/60 dark:hover:bg-dark-700/30"
            >
              <td class="py-3 pr-3">
                <div class="font-medium text-gray-900 dark:text-white">{{ shortGroupName(g.name) }}</div>
                <div class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                  {{ g.options.model || t('groupMonitor.groups.selectModelHint') }}
                  <span v-if="!g.key_id" class="ml-1 text-amber-600 dark:text-amber-400">
                    · {{ t('groupMonitor.groups.missingKeyTag') }}
                  </span>
                </div>
              </td>
              <td class="px-3 py-3">
                <button
                  v-if="groupCounts(g.id)?.valid"
                  type="button"
                  class="text-left hover:underline"
                  @click="emit('open-group-history', g.id)"
                >
                  <div class="font-semibold text-gray-900 dark:text-white">
                    {{ formatMonitorRate(groupCounts(g.id)!, t('groupMonitor.groups.noSamples')) }}
                  </div>
                  <div class="text-xs text-gray-500 dark:text-gray-400">
                    {{
                      t('groupMonitor.groups.degradedRatio', {
                        degraded: groupCounts(g.id)!.degraded,
                        valid: groupCounts(g.id)!.valid,
                      })
                    }}
                  </div>
                </button>
                <span v-else class="text-xs text-gray-400">{{ t('groupMonitor.groups.noSamples') }}</span>
              </td>
              <td class="px-3 py-3">
                <button
                  type="button"
                  class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                  :class="statusBadgeClass(g.running ? 'running' : latestRecord(g.id)?.status)"
                  @click="
                    latestRecord(g.id) ? emit('select-record', latestRecord(g.id)!) : openEditModal(g)
                  "
                >
                  {{
                    g.running
                      ? t('groupMonitor.status.running')
                      : latestRecord(g.id)
                        ? t(`groupMonitor.status.${latestRecord(g.id)!.status}`)
                        : g.key_id
                          ? t('groupMonitor.status.unchecked')
                          : t('groupMonitor.status.missingKey')
                  }}
                </button>
              </td>
              <td class="max-w-[140px] truncate px-3 py-3 text-gray-700 dark:text-gray-300">
                {{
                  latestRecord(g.id) && latestRecord(g.id)!.status !== 'error'
                    ? latestRecord(g.id)!.answer
                    : '—'
                }}
              </td>
              <td class="whitespace-nowrap px-3 py-3 text-xs text-gray-500 dark:text-gray-400">
                {{ formatBeijingTime(latestRecord(g.id)?.time) }}
              </td>
              <td class="px-3 py-3">
                <label class="inline-flex cursor-pointer items-center gap-1.5 text-xs">
                  <input
                    type="checkbox"
                    class="h-4 w-4 accent-blue-600"
                    :checked="g.options.enabled"
                    :disabled="busy.toggleId === g.id"
                    @change="toggleGroupSchedule(g, ($event.target as HTMLInputElement).checked)"
                  />
                  <span class="text-gray-500 dark:text-gray-400">{{ g.options.minutes / 60 }}h</span>
                </label>
              </td>
              <td class="whitespace-nowrap py-3 pl-3 text-right">
                <button
                  type="button"
                  class="btn btn-secondary btn-xs mr-1.5"
                  :disabled="!isGroupReady(g) || g.running || busy.runId === g.id"
                  @click="handleRunGroup(g)"
                >
                  {{ t('groupMonitor.actions.runNow') }}
                </button>
                <button type="button" class="btn btn-secondary btn-xs" @click="openEditModal(g)">
                  {{ t('groupMonitor.actions.settings') }}
                </button>
              </td>
            </tr>
            <tr v-if="!filteredGroups.length">
              <td colspan="7" class="py-10 text-center text-sm text-gray-400">
                {{ t('groupMonitor.groups.empty') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal: Check Rules -->
    <BaseDialog
      :show="ruleModalOpen"
      :title="t('groupMonitor.modals.rulesTitle')"
      width="normal"
      :close-on-click-outside="true"
      @close="ruleModalOpen = false"
    >
      <p class="text-xs text-gray-600 dark:text-gray-300">
        {{ t('groupMonitor.modals.rulesDesc') }}
      </p>
      <pre
        class="mt-3 whitespace-pre-wrap rounded-2xl bg-gray-50 p-4 text-xs leading-relaxed text-gray-700 dark:bg-dark-900 dark:text-gray-300"
      >{{ state.question }}</pre>
    </BaseDialog>

    <!-- Modal: Group Settings -->
    <BaseDialog
      :show="Boolean(editGroup)"
      :title="t('groupMonitor.modals.editTitle')"
      width="narrow"
      :close-on-click-outside="true"
      @close="editGroup = null"
    >
      <form v-if="editGroup" id="gm-edit-group-form" class="space-y-4" @submit.prevent="handleSaveGroup">
        <p class="text-xs text-gray-500 dark:text-gray-400">
          {{ shortGroupName(editGroup.name) }} ·
          {{
            editGroup.key_id
              ? t('groupMonitor.modals.dedicatedKeyLabel', { id: editGroup.key_id })
              : t('groupMonitor.status.missingKey')
          }}
        </p>

        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.modals.apiLabel') }}
          <select v-model="editForm.api" class="input mt-1 w-full">
            <option value="responses">{{ t('groupMonitor.modals.apiResponses') }}</option>
            <option value="chat">{{ t('groupMonitor.modals.apiChat') }}</option>
          </select>
        </label>

        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.modals.modelLabel') }}
          <input
            v-model.trim="editForm.model"
            list="gm-model-options"
            class="input mt-1 w-full"
            :placeholder="t('groupMonitor.modals.modelPlaceholder')"
          />
          <datalist id="gm-model-options">
            <option v-for="m in editModels" :key="m" :value="m" />
          </datalist>
        </label>

        <div class="grid grid-cols-2 gap-3">
          <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
            {{ t('groupMonitor.modals.effortLabel') }}
            <select v-model="editForm.effort" class="input mt-1 w-full">
              <option value="auto">{{ t('groupMonitor.modals.effort.auto') }}</option>
              <option value="low">{{ t('groupMonitor.modals.effort.low') }}</option>
              <option value="medium">{{ t('groupMonitor.modals.effort.medium') }}</option>
              <option value="high">{{ t('groupMonitor.modals.effort.high') }}</option>
              <option value="xhigh">{{ t('groupMonitor.modals.effort.xhigh') }}</option>
            </select>
          </label>
          <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
            {{ t('groupMonitor.modals.intervalHoursLabel') }}
            <input v-model.number="editForm.hours" type="number" min="1" max="24" class="input mt-1 w-full" />
          </label>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
            {{ t('groupMonitor.modals.startHourLabel') }}
            <select v-model.number="editForm.start_hour" class="input mt-1 w-full">
              <option v-for="h in 24" :key="h - 1" :value="h - 1">{{ String(h - 1).padStart(2, '0') }}:00</option>
            </select>
          </label>
          <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
            {{ t('groupMonitor.modals.endHourLabel') }}
            <select v-model.number="editForm.end_hour" class="input mt-1 w-full">
              <option v-for="h in 24" :key="h - 1" :value="h - 1">{{ String(h - 1).padStart(2, '0') }}:00</option>
            </select>
          </label>
        </div>

        <label class="flex cursor-pointer items-center justify-between text-sm text-gray-800 dark:text-gray-200">
          <span>{{ t('groupMonitor.modals.enableScheduleLabel') }}</span>
          <input v-model="editForm.enabled" type="checkbox" class="h-4 w-4 accent-blue-600" />
        </label>
      </form>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="editGroup = null">
            {{ t('groupMonitor.actions.cancel') }}
          </button>
          <button
            type="submit"
            form="gm-edit-group-form"
            class="btn btn-primary btn-sm"
            :disabled="busy.saveGroup"
          >
            {{ t('groupMonitor.actions.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Modal: Batch Run -->
    <BaseDialog
      :show="batchModalOpen"
      :title="t('groupMonitor.modals.batchTitle')"
      width="narrow"
      :close-on-click-outside="true"
      @close="batchModalOpen = false"
    >
      <p class="text-xs text-gray-500 dark:text-gray-400">
        {{ t('groupMonitor.modals.batchDesc') }}
      </p>
      <div class="mt-3 max-h-64 space-y-2 overflow-y-auto">
        <label
          v-for="g in runnableGroups"
          :key="g.id"
          class="flex cursor-pointer items-center justify-between rounded-xl bg-gray-50 px-3 py-2 text-xs dark:bg-dark-900/60"
        >
          <span class="flex items-center gap-2">
            <input v-model="batchSelected" type="checkbox" :value="g.id" class="h-4 w-4 accent-blue-600" />
            <span class="font-medium text-gray-900 dark:text-white">{{ shortGroupName(g.name) }}</span>
          </span>
          <span class="text-gray-400">{{ g.options.model }}</span>
        </label>
        <p v-if="!runnableGroups.length" class="py-4 text-center text-xs text-gray-400">
          {{ t('groupMonitor.modals.batchEmpty') }}
        </p>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="batchModalOpen = false">
            {{ t('groupMonitor.actions.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="!batchSelected.length || busy.batch"
            @click="handleRunBatch"
          >
            {{ t('groupMonitor.actions.startCheck', { count: batchSelected.length }) }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import {
  groupMonitorAPI,
  type GroupMonitorGroup,
  type GroupMonitorRecord,
  type GroupMonitorState,
} from '@/api/admin/groupMonitor'
import {
  extractErrMessage,
  formatBeijingTime,
  formatMonitorRate,
  isGroupReady,
  shortGroupName,
  statusBadgeClass,
} from './utils'

const props = defineProps<{
  state: GroupMonitorState
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'open-group-history', id: number): void
  (e: 'select-record', record: GroupMonitorRecord): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const groupFilters = [
  { key: 'all', labelKey: 'groupMonitor.filters.all' },
  { key: 'active', labelKey: 'groupMonitor.filters.active' },
  { key: 'missing', labelKey: 'groupMonitor.filters.missing' },
] as const

const groupFilter = ref<'all' | 'active' | 'missing'>('all')
const searchQuery = ref('')
const ruleModalOpen = ref(false)
const batchModalOpen = ref(false)
const batchSelected = ref<number[]>([])
const editGroup = ref<GroupMonitorGroup | null>(null)
const editModels = ref<string[]>([])
const editForm = reactive({
  api: 'responses' as 'responses' | 'chat',
  model: 'gpt-5.6-sol',
  effort: 'medium' as 'auto' | 'low' | 'medium' | 'high' | 'xhigh',
  hours: 1,
  start_hour: 9,
  end_hour: 18,
  enabled: false,
})

const busy = reactive({
  toggleId: 0,
  runId: 0,
  saveGroup: false,
  batch: false,
})

const groupCounts = (id: number) => props.state.stats.groups[id]?.counts
const latestRecord = (id: number) => props.state.stats.groups[id]?.latest
const runnableGroups = computed(() => props.state.groups.filter((g) => isGroupReady(g) && !g.running))

const filteredGroups = computed(() => {
  const q = searchQuery.value.toLowerCase()
  return props.state.groups.filter((g) => {
    if (groupFilter.value === 'active' && !g.options.enabled) return false
    if (groupFilter.value === 'missing' && isGroupReady(g)) return false
    if (!q) return true
    return [g.id, g.name, g.options.model].join(' ').toLowerCase().includes(q)
  })
})

async function openEditModal(g: GroupMonitorGroup) {
  editGroup.value = g
  editForm.api = g.options.api
  editForm.model = g.options.model
  editForm.effort = g.options.effort || 'medium'
  editForm.hours = Math.max(1, Math.round(g.options.minutes / 60))
  editForm.start_hour = g.options.start_hour
  editForm.end_hour = g.options.end_hour
  editForm.enabled = g.options.enabled
  editModels.value = []
  if (g.key_id) {
    try {
      editModels.value = [...new Set(await groupMonitorAPI.getGroupModels(g.id))]
    } catch {
      // Allow manual entry if lookup fails.
    }
  }
}

async function handleSaveGroup() {
  if (!editGroup.value) return
  busy.saveGroup = true
  try {
    await groupMonitorAPI.configureGroup(editGroup.value.id, {
      enabled: editForm.enabled,
      minutes: editForm.hours * 60,
      model: editForm.model,
      api: editForm.api,
      effort: editForm.effort,
      start_hour: editForm.start_hour,
      end_hour: editForm.end_hour,
    })
    editGroup.value = null
    emit('refresh')
    appStore.showSuccess(t('groupMonitor.toasts.groupSaved'))
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    busy.saveGroup = false
  }
}

async function toggleGroupSchedule(g: GroupMonitorGroup, enabled: boolean) {
  if (!isGroupReady(g) && enabled) {
    openEditModal(g)
    return
  }
  busy.toggleId = g.id
  try {
    await groupMonitorAPI.configureGroup(g.id, {
      enabled,
      minutes: g.options.minutes,
      model: g.options.model,
      api: g.options.api,
      effort: g.options.effort || 'medium',
      start_hour: g.options.start_hour,
      end_hour: g.options.end_hour,
    })
    emit('refresh')
    appStore.showSuccess(
      enabled ? t('groupMonitor.toasts.scheduleEnabled') : t('groupMonitor.toasts.scheduleDisabled'),
    )
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
    emit('refresh')
  } finally {
    busy.toggleId = 0
  }
}

async function handleRunGroup(g: GroupMonitorGroup) {
  busy.runId = g.id
  try {
    await groupMonitorAPI.runGroup(g.id)
    emit('refresh')
    appStore.showSuccess(t('groupMonitor.toasts.checkStarted'))
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    busy.runId = 0
  }
}

function openBatchModal() {
  batchSelected.value = runnableGroups.value.filter((g) => g.options.enabled).map((g) => g.id)
  batchModalOpen.value = true
}

async function handleRunBatch() {
  busy.batch = true
  try {
    const ids = [...batchSelected.value]
    await groupMonitorAPI.runBatch(ids)
    batchModalOpen.value = false
    emit('refresh')
    appStore.showSuccess(t('groupMonitor.toasts.batchStarted', { count: ids.length }))
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    busy.batch = false
  }
}
</script>
