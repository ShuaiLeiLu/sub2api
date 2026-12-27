<template>
  <div class="card">
    <div class="border-b border-black/[0.08] px-6 py-4">
      <h2 class="text-base font-semibold tracking-tight text-[#1D1D1F]">{{ t('dashboard.quickActions') }}</h2>
    </div>
    <div class="space-y-2.5 p-4">
      <button @click="router.push('/keys')" class="group flex w-full items-center gap-3.5 rounded-[14px] bg-[#F5F5F7] p-3.5 text-left transition-all duration-200 hover:bg-black/[0.07] active:scale-[0.99]">
        <div class="module-tile module-tile-lg bg-[#FF9F0A]">
          <Icon name="key" size="md" class="text-white" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-semibold text-[#1D1D1F]">{{ t('dashboard.createApiKey') }}</p>
          <p class="text-xs text-[#6E6E73]">{{ t('dashboard.generateNewKey') }}</p>
        </div>
        <Icon name="chevronRight" size="md" class="text-[#AEAEB2]" />
      </button>

      <button @click="router.push('/usage')" class="group flex w-full items-center gap-3.5 rounded-[14px] bg-[#F5F5F7] p-3.5 text-left transition-all duration-200 hover:bg-black/[0.07] active:scale-[0.99]">
        <div class="module-tile module-tile-lg bg-[#32ADE6]">
          <Icon name="chart" size="md" class="text-white" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-semibold text-[#1D1D1F]">{{ t('dashboard.viewUsage') }}</p>
          <p class="text-xs text-[#6E6E73]">{{ t('dashboard.checkDetailedLogs') }}</p>
        </div>
        <Icon name="chevronRight" size="md" class="text-[#AEAEB2]" />
      </button>

      <button v-if="canUseBatchImage" @click="router.push('/batch-image')" class="group flex w-full items-center gap-3.5 rounded-[14px] bg-[#F5F5F7] p-3.5 text-left transition-all duration-200 hover:bg-black/[0.07] active:scale-[0.99]">
        <div class="module-tile module-tile-lg bg-[#BF5AF2]">
          <Icon name="sparkles" size="md" class="text-white" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-semibold text-[#1D1D1F]">{{ t('dashboard.batchImageAgent') }}</p>
          <p class="text-xs text-[#6E6E73]">{{ t('dashboard.batchImageAgentDesc') }}</p>
        </div>
        <Icon name="chevronRight" size="md" class="text-[#AEAEB2]" />
      </button>

      <button @click="router.push('/redeem')" class="group flex w-full items-center gap-3.5 rounded-[14px] bg-[#F5F5F7] p-3.5 text-left transition-all duration-200 hover:bg-black/[0.07] active:scale-[0.99]">
        <div class="module-tile module-tile-lg bg-[#FF453A]">
          <Icon name="gift" size="md" class="text-white" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-semibold text-[#1D1D1F]">{{ t('dashboard.redeemCode') }}</p>
          <p class="text-xs text-[#6E6E73]">{{ t('dashboard.addBalanceWithCode') }}</p>
        </div>
        <Icon name="chevronRight" size="md" class="text-[#AEAEB2]" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
const router = useRouter()
const { t } = useI18n()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

onMounted(() => {
  void refreshBatchImageAccess()
})
</script>
