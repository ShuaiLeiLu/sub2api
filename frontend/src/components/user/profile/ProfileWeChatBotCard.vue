<template>
  <div class="card">
    <div class="flex items-start justify-between gap-4 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <div>
        <h2 class="text-lg font-medium text-gray-900 dark:text-white">
          微信机器人绑定
        </h2>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          绑定微信后，可私聊机器人查询账户余额、活跃订阅、用量统计及兑换卡密。
        </p>
      </div>
      <RouterLink
        v-if="!loading && !status.bound"
        to="/bind-wechat"
        class="btn btn-primary shrink-0"
      >
        去绑定
      </RouterLink>
    </div>

    <div class="px-6 py-5">
      <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">
        正在加载绑定状态...
      </div>
      <div v-else-if="status.bound" class="flex flex-wrap items-center justify-between gap-4">
        <div class="space-y-1 text-sm">
          <div class="flex items-center gap-2">
            <span class="inline-flex items-center rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">
              已绑定
            </span>
            <span class="font-medium text-gray-900 dark:text-white">
              {{ status.wechat_name || '微信用户' }}
            </span>
            <span v-if="status.wxid_masked" class="font-mono text-xs text-gray-500 dark:text-gray-400">
              {{ status.wxid_masked }}
            </span>
          </div>
          <p v-if="status.bound_at" class="text-xs text-gray-500 dark:text-gray-400">
            绑定时间：{{ formatTime(status.bound_at) }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-secondary text-red-600 hover:text-red-700 dark:text-red-400"
          :disabled="busy"
          @click="handleUnbind"
        >
          {{ busy ? '解绑中...' : '解除绑定' }}
        </button>
      </div>
      <div v-else class="text-sm text-gray-500 dark:text-gray-400">
        暂未绑定微信。私聊微信机器人发送 <code class="font-mono text-gray-800 dark:text-gray-200">/绑定</code> 获取确认链接即可完成绑定。
      </div>
      <p v-if="errorMsg" class="mt-3 text-sm text-red-600 dark:text-red-400">
        {{ errorMsg }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { wechatBotBindAPI, type WeChatBotBindingStatus } from '@/api/wechatBotBind'

const loading = ref(true)
const busy = ref(false)
const errorMsg = ref('')
const status = ref<WeChatBotBindingStatus>({ bound: false })

function formatTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return date.toLocaleString()
}

async function fetchStatus(): Promise<void> {
  loading.value = true
  errorMsg.value = ''
  try {
    status.value = await wechatBotBindAPI.getMyBinding()
  } catch {
    status.value = { bound: false }
  } finally {
    loading.value = false
  }
}

async function handleUnbind(): Promise<void> {
  busy.value = true
  errorMsg.value = ''
  try {
    await wechatBotBindAPI.unbind()
    status.value = { bound: false }
  } catch {
    errorMsg.value = '解除绑定失败，请稍后重试。'
  } finally {
    busy.value = false
  }
}

onMounted(() => {
  void fetchStatus()
})
</script>
