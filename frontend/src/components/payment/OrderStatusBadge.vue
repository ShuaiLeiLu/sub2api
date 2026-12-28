<template>
  <span
    class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
    :class="statusClass"
  >
    {{ statusLabel }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { OrderStatus } from '@/types/payment'

const props = defineProps<{
  status: OrderStatus
}>()

const { t } = useI18n()

const statusMap: Record<OrderStatus, { key: string; class: string }> = {
  PENDING: { key: 'payment.status.pending', class: 'bg-[#FF9500]/12 text-[#A35200]' },
  PAID: { key: 'payment.status.paid', class: 'bg-[#0071E3]/10 text-[#0066CC]' },
  RECHARGING: { key: 'payment.status.recharging', class: 'bg-[#0071E3]/10 text-[#0066CC]' },
  COMPLETED: { key: 'payment.status.completed', class: 'bg-[#30D158]/12 text-[#1C7F35]' },
  EXPIRED: { key: 'payment.status.expired', class: 'bg-black/[0.06] text-[#6E6E73]' },
  CANCELLED: { key: 'payment.status.cancelled', class: 'bg-black/[0.06] text-[#6E6E73]' },
  FAILED: { key: 'payment.status.failed', class: 'bg-[#FF3B30]/10 text-[#C4271E]' },
  REFUND_REQUESTED: { key: 'payment.status.refund_requested', class: 'bg-[#FF9500]/12 text-[#A35200]' },
  REFUNDING: { key: 'payment.status.refunding', class: 'bg-[#FF9500]/12 text-[#A35200]' },
  REFUND_PENDING: { key: 'payment.status.refund_pending', class: 'bg-[#FF9500]/12 text-[#A35200]' },
  REFUNDED: { key: 'payment.status.refunded', class: 'bg-black/[0.06] text-[#424245]' },
  PARTIALLY_REFUNDED: { key: 'payment.status.partially_refunded', class: 'bg-black/[0.06] text-[#424245]' },
  REFUND_FAILED: { key: 'payment.status.refund_failed', class: 'bg-[#FF3B30]/10 text-[#C4271E]' },
}

const statusLabel = computed(() => {
  const entry = statusMap[props.status]
  return entry ? t(entry.key) : props.status
})

const statusClass = computed(() => {
  const entry = statusMap[props.status]
  return entry?.class ?? 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-400'
})
</script>
