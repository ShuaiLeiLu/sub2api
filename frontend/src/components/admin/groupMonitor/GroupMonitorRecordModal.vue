<template>
  <BaseDialog
    :show="Boolean(record)"
    :title="t('groupMonitor.modals.recordTitle')"
    width="normal"
    :close-on-click-outside="true"
    @close="emit('close')"
  >
    <div v-if="record" class="space-y-4">
      <dl class="grid grid-cols-2 gap-2 text-xs">
        <dt class="text-gray-500 dark:text-gray-400">{{ t('groupMonitor.modals.recordGroup') }}</dt>
        <dd class="text-right font-medium text-gray-900 dark:text-white">
          {{ shortGroupName(record.name) }}
        </dd>
        <dt class="text-gray-500 dark:text-gray-400">{{ t('groupMonitor.modals.recordModelApi') }}</dt>
        <dd class="text-right text-gray-900 dark:text-white">{{ record.model }} · {{ record.api }}</dd>
        <dt class="text-gray-500 dark:text-gray-400">{{ t('groupMonitor.modals.recordStatusLatency') }}</dt>
        <dd class="text-right text-gray-900 dark:text-white">
          {{ t(`groupMonitor.status.${record.status}`) }} · {{ (record.ms / 1000).toFixed(2) }} s
        </dd>
        <dt class="text-gray-500 dark:text-gray-400">{{ t('groupMonitor.modals.recordTimeWechat') }}</dt>
        <dd class="text-right text-gray-900 dark:text-white">
          {{ formatBeijingTime(record.time, true) }} · {{ record.push }}
        </dd>
      </dl>
      <pre
        class="max-h-60 overflow-auto whitespace-pre-wrap rounded-2xl bg-gray-50 p-4 text-xs text-gray-700 dark:bg-dark-900 dark:text-gray-300"
      >{{ record.answer }}</pre>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { GroupMonitorRecord } from '@/api/admin/groupMonitor'
import { formatBeijingTime, shortGroupName } from './utils'

defineProps<{
  record: GroupMonitorRecord | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const { t } = useI18n()
</script>
