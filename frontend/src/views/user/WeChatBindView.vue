<template>
  <AppLayout>
    <div class="mx-auto max-w-xl py-4 sm:py-8">
      <section class="card p-6 sm:p-8" :aria-busy="loading || submitting">
        <div class="mb-6 flex items-start gap-3">
          <div class="rounded-xl bg-emerald-50 p-3 text-emerald-600 dark:bg-emerald-900/20 dark:text-emerald-400">
            <Icon name="chat" size="lg" />
          </div>
          <div>
            <h1 class="text-xl font-semibold text-gray-900 dark:text-white">
              绑定微信机器人
            </h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              确认后即可在微信私聊中查询账户余额、活跃订阅、用量统计及兑换卡密。
            </p>
          </div>
        </div>

        <div
          v-if="authStore.user?.email"
          class="mb-5 rounded-xl border border-gray-200 bg-gray-50 px-4 py-3 text-sm dark:border-dark-700 dark:bg-dark-900"
        >
          <span class="text-gray-500 dark:text-gray-400">当前登录账号：</span>
          <span class="font-medium text-gray-900 dark:text-white">{{ authStore.user.email }}</span>
        </div>

        <div v-if="doneStatus" class="space-y-4">
          <div class="rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-800 dark:border-emerald-800 dark:bg-emerald-900/20 dark:text-emerald-200">
            <p class="font-semibold">微信账号绑定成功</p>
            <p class="mt-1">
              已绑定微信：{{ doneStatus.wechat_name || doneStatus.wxid_masked }}
              <span v-if="doneStatus.wechat_name && doneStatus.wxid_masked" class="ml-1 font-mono text-xs opacity-80">
                ({{ doneStatus.wxid_masked }})
              </span>
            </p>
            <p class="mt-2 text-xs opacity-90">
              现在可以返回微信私聊机器人，发送 <code class="font-mono">/账户</code> 或 <code class="font-mono">/余额</code> 体验。
            </p>
          </div>
          <div class="flex justify-end gap-3">
            <RouterLink to="/profile" class="btn btn-secondary">前往个人资料</RouterLink>
            <RouterLink to="/dashboard" class="btn btn-primary">返回控制台</RouterLink>
          </div>
        </div>

        <template v-else>
          <form class="mb-5 flex gap-2" @submit.prevent="loadPreview">
            <input
              v-model.trim="codeInput"
              type="text"
              maxlength="16"
              class="input flex-1 font-mono uppercase tracking-wider"
              placeholder="输入微信私聊获取的 8 位绑定码"
              :disabled="loading || submitting"
            />
            <button
              type="submit"
              class="btn btn-secondary shrink-0"
              :disabled="loading || submitting || !codeInput"
            >
              {{ loading ? '校验中...' : '校验' }}
            </button>
          </form>

          <p v-if="errorMsg" role="alert" class="mb-4 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">
            {{ errorMsg }}
          </p>

          <div
            v-if="preview"
            class="space-y-5 rounded-xl border border-gray-200 bg-gray-50 p-5 dark:border-dark-700 dark:bg-dark-900"
          >
            <dl class="space-y-3 text-sm">
              <div class="flex items-center justify-between gap-4">
                <dt class="text-gray-500 dark:text-gray-400">待绑定微信</dt>
                <dd class="font-semibold text-gray-900 dark:text-white">
                  {{ preview.wechat_name || '微信用户' }}
                </dd>
              </div>
              <div class="flex items-center justify-between gap-4">
                <dt class="text-gray-500 dark:text-gray-400">微信标识</dt>
                <dd class="font-mono text-xs text-gray-700 dark:text-gray-200">
                  {{ preview.wxid_masked }}
                </dd>
              </div>
              <div class="flex items-center justify-between gap-4">
                <dt class="text-gray-500 dark:text-gray-400">绑定码有效期</dt>
                <dd class="text-gray-700 dark:text-gray-200">
                  约 {{ Math.max(1, Math.ceil(preview.expires_in / 60)) }} 分钟
                </dd>
              </div>
            </dl>

            <p
              v-if="preview.wxid_bound_to_other"
              class="rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:bg-amber-900/20 dark:text-amber-300"
            >
              该微信号已绑定到其他账户，请先在微信私聊发送 /解绑 后再重新绑定。
            </p>
            <p
              v-else-if="preview.current_user_bound && !preview.same_binding"
              class="rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:bg-amber-900/20 dark:text-amber-300"
            >
              当前账户已绑定其他微信号（{{ preview.current_user_wechat_name || preview.current_user_wxid_masked }}），请先在个人资料中解绑后再绑定新微信号。
            </p>

            <div class="flex justify-end gap-3 border-t border-gray-200 pt-4 dark:border-dark-700">
              <RouterLink to="/profile" class="btn btn-secondary">取消</RouterLink>
              <button
                type="button"
                class="btn btn-primary"
                :disabled="submitting || preview.wxid_bound_to_other || (preview.current_user_bound && !preview.same_binding)"
                @click="confirmBinding"
              >
                {{ submitting ? '绑定中...' : '确认绑定' }}
              </button>
            </div>
          </div>

          <div
            v-else-if="!loading"
            class="rounded-xl border border-dashed border-gray-200 px-4 py-6 text-center text-sm text-gray-500 dark:border-dark-700 dark:text-gray-400"
          >
            请先在微信私聊机器人发送 <code class="font-mono font-semibold text-gray-800 dark:text-gray-200">/绑定</code> 获取专属绑定链接或 8 位绑定码。
          </div>
        </template>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { Icon } from '@/components/icons'
import { useAuthStore } from '@/stores/auth'
import {
  wechatBotBindAPI,
  type WeChatBotBindPreview,
  type WeChatBotBindingStatus
} from '@/api/wechatBotBind'

const route = useRoute()
const authStore = useAuthStore()

const codeInput = ref('')
const loading = ref(false)
const submitting = ref(false)
const errorMsg = ref('')
const preview = ref<WeChatBotBindPreview | null>(null)
const doneStatus = ref<WeChatBotBindingStatus | null>(null)

function extractError(err: unknown, fallback: string): string {
  const e = err as { response?: { data?: { message?: string } }; message?: string } | null
  return e?.response?.data?.message || e?.message || fallback
}

async function loadPreview(): Promise<void> {
  const code = codeInput.value.trim()
  if (!code) return
  loading.value = true
  errorMsg.value = ''
  preview.value = null
  try {
    preview.value = await wechatBotBindAPI.preview(code)
  } catch (err) {
    errorMsg.value = extractError(err, '绑定码无效或已过期，请在微信重新发送 /绑定 获取。')
  } finally {
    loading.value = false
  }
}

async function confirmBinding(): Promise<void> {
  if (!preview.value) return
  submitting.value = true
  errorMsg.value = ''
  try {
    doneStatus.value = await wechatBotBindAPI.confirm(preview.value.code)
  } catch (err) {
    errorMsg.value = extractError(err, '绑定失败，请稍后重试。')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  const q = route.query.code
  if (typeof q === 'string' && q.trim()) {
    codeInput.value = q.trim().toUpperCase()
    void loadPreview()
  }
})
</script>
