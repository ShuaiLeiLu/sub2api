<template>
  <BaseDialog
    :show="show"
    :title="t('channelStatus.iq.modalTitle')"
    width="normal"
    :close-on-click-outside="true"
    @close="$emit('close')"
  >
    <div v-if="record" class="space-y-4">
      <p class="text-xs text-gray-500 dark:text-gray-400">
        {{
          t('channelStatus.iq.modalSubtitle', {
            time: formattedTime,
            model: record.model || monitorName || '—',
          })
        }}
      </p>

      <div
        class="space-y-3 rounded-2xl border border-gray-100 bg-gray-50/80 p-4 dark:border-dark-700 dark:bg-dark-900/50"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="text-xs font-semibold text-gray-800 dark:text-gray-100">
            {{
              t('channelStatus.iq.modalAnswerLine', {
                expected: record.expected || '21',
                answer: record.answer || '—',
              })
            }}
          </div>
          <div class="flex items-center gap-2 text-xs">
            <span v-if="record.ms > 0" class="font-mono text-gray-400 tabular-nums">{{ record.ms }} ms</span>
            <span
              class="inline-flex rounded-full px-2 py-0.5 text-[11px] font-semibold"
              :class="statusClass"
            >
              {{ t(`channelStatus.iq.status.${record.status}`) }}
            </span>
          </div>
        </div>

        <div v-if="record.reasoning" class="space-y-1">
          <div class="text-[11px] font-semibold text-gray-500 dark:text-gray-400">
            {{ t('channelStatus.iq.modalReasoningLabel') }}
          </div>
          <pre
            class="max-h-60 overflow-auto whitespace-pre-wrap break-words rounded-xl bg-white p-3 font-sans text-xs leading-relaxed text-gray-700 dark:bg-dark-800 dark:text-gray-200"
          >{{ record.reasoning }}</pre>
        </div>

        <div v-if="record.full_reply" class="space-y-1">
          <div v-if="record.reasoning" class="text-[11px] font-semibold text-gray-500 dark:text-gray-400">
            {{ t('channelStatus.iq.modalReplyLabel') }}
          </div>
          <pre
            class="max-h-72 overflow-auto whitespace-pre-wrap break-words rounded-xl bg-white p-3 font-sans text-xs leading-relaxed text-gray-800 dark:bg-dark-800 dark:text-gray-100"
          >{{ record.full_reply }}</pre>
        </div>

        <p
          v-if="!record.reasoning && !record.full_reply"
          class="text-xs leading-relaxed text-gray-600 dark:text-gray-300"
        >
          {{ t('channelStatus.iq.modalNoReasoning', { answer: record.answer || '—' }) }}
        </p>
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
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorIQRecord } from '@/api/channelMonitor'
import BaseDialog from '@/components/common/BaseDialog.vue'

const props = defineProps<{
  show: boolean
  record: UserMonitorIQRecord | null
  monitorName?: string
}>()

defineEmits<{
  (e: 'close'): void
}>()

const { t } = useI18n()

const formattedTime = computed(() => {
  if (!props.record?.time) return '—'
  return new Date(props.record.time * 1000).toLocaleString()
})

const statusClass = computed(() => {
  switch (props.record?.status) {
    case 'full':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
    case 'deviated':
      return 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-300'
    default:
      return 'bg-rose-100 text-rose-700 dark:bg-rose-500/15 dark:text-rose-300'
  }
})
</script>
