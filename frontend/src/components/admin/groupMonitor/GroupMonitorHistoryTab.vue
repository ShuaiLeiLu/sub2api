<template>
  <section class="space-y-4">
    <div class="card p-5">
      <div class="mb-4 flex flex-wrap items-center gap-3">
        <select
          :value="historyGroup"
          class="input h-9 w-full py-1 text-xs sm:w-52"
          @change="onGroupChange(($event.target as HTMLSelectElement).value)"
        >
          <option value="">{{ t('groupMonitor.filters.allGroups') }}</option>
          <option v-for="g in state.groups" :key="g.id" :value="g.id">
            {{ shortGroupName(g.name) }}
          </option>
        </select>
        <select
          :value="historyStatus"
          class="input h-9 w-full py-1 text-xs sm:w-36"
          @change="emit('update:historyStatus', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">{{ t('groupMonitor.filters.allStatuses') }}</option>
          <option value="ok">{{ t('groupMonitor.status.ok') }}</option>
          <option value="degraded">{{ t('groupMonitor.status.degraded') }}</option>
          <option value="error">{{ t('groupMonitor.status.error') }}</option>
        </select>
        <span class="ml-auto text-xs text-gray-500 dark:text-gray-400">
          {{ t('groupMonitor.filters.totalRecords', { count: state.total }) }}
        </span>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
          <thead>
            <tr class="text-left text-xs text-gray-500 dark:text-gray-400">
              <th class="py-2.5 pr-3">{{ t('groupMonitor.history.columns.groupModel') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.history.columns.status') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.history.columns.answer') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.history.columns.checkedAt') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.history.columns.latency') }}</th>
              <th class="px-3 py-2.5">{{ t('groupMonitor.history.columns.trigger') }}</th>
              <th class="py-2.5 pl-3 text-right">{{ t('groupMonitor.history.columns.wechat') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-700/70">
            <tr
              v-for="r in state.records"
              :key="r.id"
              class="cursor-pointer hover:bg-gray-50/70 dark:hover:bg-dark-700/40"
              @click="emit('select-record', r)"
            >
              <td class="py-2.5 pr-3">
                <div class="font-medium text-gray-900 dark:text-white">{{ shortGroupName(r.name) }}</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">{{ r.model }}</div>
              </td>
              <td class="px-3 py-2.5">
                <span
                  class="inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium"
                  :class="statusBadgeClass(r.status)"
                >
                  {{ t(`groupMonitor.status.${r.status}`) }}
                </span>
              </td>
              <td class="max-w-[140px] truncate px-3 py-2.5 text-gray-700 dark:text-gray-300">
                {{ r.status === 'error' ? '—' : r.answer }}
              </td>
              <td class="whitespace-nowrap px-3 py-2.5 text-xs text-gray-500 dark:text-gray-400">
                {{ formatBeijingTime(r.time, true) }}
              </td>
              <td class="whitespace-nowrap px-3 py-2.5 text-xs text-gray-500 dark:text-gray-400">
                {{ (r.ms / 1000).toFixed(1) }} s
              </td>
              <td class="px-3 py-2.5 text-xs text-gray-500 dark:text-gray-400">
                {{ r.scheduled ? t('groupMonitor.history.scheduled') : t('groupMonitor.history.manual') }}
              </td>
              <td
                class="max-w-[140px] truncate py-2.5 pl-3 text-right text-xs text-gray-500 dark:text-gray-400"
              >
                {{ r.push }}
              </td>
            </tr>
            <tr v-if="!state.records.length">
              <td colspan="7" class="py-10 text-center text-sm text-gray-400">
                {{ t('groupMonitor.history.empty') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="totalPages > 1" class="mt-4 flex items-center justify-center gap-4 text-xs">
        <button
          type="button"
          class="btn btn-secondary btn-xs"
          :disabled="page <= 0"
          @click="emit('change-page', page - 1)"
        >
          {{ t('groupMonitor.actions.prevPage') }}
        </button>
        <span class="text-gray-500 dark:text-gray-400">{{ page + 1 }} / {{ totalPages }}</span>
        <button
          type="button"
          class="btn btn-secondary btn-xs"
          :disabled="page + 1 >= totalPages"
          @click="emit('change-page', page + 1)"
        >
          {{ t('groupMonitor.actions.nextPage') }}
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { GroupMonitorRecord, GroupMonitorState } from '@/api/admin/groupMonitor'
import { formatBeijingTime, shortGroupName, statusBadgeClass } from './utils'

const props = defineProps<{
  state: GroupMonitorState
  historyGroup: number | ''
  historyStatus: string
  page: number
}>()

const emit = defineEmits<{
  (e: 'update:historyGroup', value: number | ''): void
  (e: 'update:historyStatus', value: string): void
  (e: 'change-page', page: number): void
  (e: 'select-record', record: GroupMonitorRecord): void
}>()

const { t } = useI18n()
const totalPages = computed(() => Math.ceil((props.state.total ?? 0) / 25))

function onGroupChange(raw: string) {
  emit('update:historyGroup', raw === '' ? '' : Number(raw))
}
</script>
