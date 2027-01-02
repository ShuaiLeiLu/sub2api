<template>
  <section class="max-w-2xl space-y-5">
    <form
      class="card space-y-5 p-6"
      @submit.prevent="handleSave"
    >
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-base font-bold text-[#1D1D1F] dark:text-white">
            {{ t('groupMonitor.wechat.title') }}
          </h2>
          <p class="mt-0.5 text-xs text-[#6E6E73] dark:text-gray-400">
            {{ t('groupMonitor.wechat.description') }}
          </p>
        </div>
        <input v-model="form.enabled" type="checkbox" class="h-5 w-5 accent-primary-600" />
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.wechat.recipientLabel') }}
          <input
            v-model.trim="form.recipient"
            maxlength="128"
            class="input mt-1.5 w-full"
            :placeholder="t('groupMonitor.wechat.recipientPlaceholder')"
          />
          <span class="mt-1 block text-[11px] font-normal text-gray-400 dark:text-gray-500">
            {{ t('groupMonitor.wechat.recipientHint') }}
          </span>
        </label>
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.wechat.timesLabel') }}
          <input
            v-model="timesText"
            class="input mt-1.5 w-full"
            :placeholder="t('groupMonitor.wechat.timesPlaceholder')"
          />
        </label>
      </div>

      <div class="text-xs text-gray-500 dark:text-gray-400">
        <span v-if="state.next_push">
          {{ t('groupMonitor.wechat.nextPush', { time: formatBeijingTime(state.next_push, true) }) }}
        </span>
        <span v-else>
          {{
            state.wechat.enabled
              ? t('groupMonitor.wechat.noPushTimes')
              : t('groupMonitor.wechat.autoDisabled')
          }}
        </span>
        <span v-if="state.latest_batch" class="ml-3">
          {{
            t('groupMonitor.wechat.latestBatch', {
              time: formatBeijingTime(state.latest_batch.started, true),
              count: state.latest_batch.count,
              status: state.latest_batch.status,
            })
          }}
        </span>
      </div>

      <hr class="border-gray-100 dark:border-dark-700" />

      <div class="grid gap-4 sm:grid-cols-2">
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.wechat.urlLabel') }}
          <input
            v-model.trim="form.url"
            type="url"
            required
            class="input mt-1.5 w-full"
            placeholder="http://127.0.0.1:18062"
          />
        </label>
        <div class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          <div class="flex items-center justify-between gap-2">
            <label for="group-monitor-wechat-token">
              {{ t('groupMonitor.wechat.accessTokenLabel') }}
            </label>
            <label
              v-if="state.wechat.has_access_token"
              class="inline-flex cursor-pointer items-center gap-1 text-[11px] font-normal text-gray-500 dark:text-gray-400"
            >
              <input v-model="clearAccessToken" type="checkbox" class="h-3.5 w-3.5 accent-primary-600" />
              {{ t('groupMonitor.wechat.clearAccessToken') }}
            </label>
          </div>
          <input
            id="group-monitor-wechat-token"
            v-model="form.accessToken"
            type="password"
            :disabled="clearAccessToken"
            class="input mt-1.5 w-full"
            :class="clearAccessToken && 'cursor-not-allowed opacity-50'"
            :placeholder="
              state.wechat.has_access_token
                ? t('groupMonitor.wechat.accessTokenKeepHint')
                : t('groupMonitor.wechat.accessTokenPlaceholder')
            "
          />
          <span class="mt-1 block text-[11px] font-normal text-gray-400 dark:text-gray-500">
            {{ t('groupMonitor.wechat.accessTokenHint') }}
          </span>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-end gap-2 pt-2">
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="busy.verify"
          @click="handleVerify"
        >
          {{ t('groupMonitor.actions.verifyConnection') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="busy.test"
          @click="handleTest"
        >
          {{ t('groupMonitor.actions.sendTest') }}
        </button>
        <button type="submit" class="btn btn-primary btn-sm" :disabled="busy.save">
          {{ t('groupMonitor.actions.save') }}
        </button>
      </div>
    </form>

    <div class="card space-y-5 p-6" data-testid="admin-wechat-notify-card">
      <div>
        <h2 class="text-base font-bold text-[#1D1D1F] dark:text-white">
          {{ t('groupMonitor.wechat.adminNotifyTitle') }}
        </h2>
        <p class="mt-0.5 text-xs text-[#6E6E73] dark:text-gray-400">
          {{ t('groupMonitor.wechat.adminNotifyDescription') }}
        </p>
      </div>

      <div
        v-if="adminNotify.recipients.length > 0"
        class="rounded-xl border border-gray-200/80 bg-gray-50/70 p-3 dark:border-dark-700 dark:bg-dark-900/50"
      >
        <div class="text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.wechat.adminRecipientsLabel', { count: adminNotify.recipients.length }) }}
        </div>
        <div class="mt-2 flex flex-wrap gap-2">
          <span
            v-for="r in adminNotify.recipients"
            :key="r.user_id"
            class="inline-flex items-center gap-1.5 rounded-full bg-white px-2.5 py-1 text-xs text-gray-700 shadow-sm ring-1 ring-gray-200 dark:bg-dark-800 dark:text-gray-200 dark:ring-dark-600"
          >
            <span class="font-medium">{{ r.email }}</span>
            <span v-if="r.wechat_name" class="text-gray-500 dark:text-gray-400">· {{ r.wechat_name }}</span>
            <span class="font-mono text-[11px] text-gray-400">({{ r.wxid_masked }})</span>
          </span>
        </div>
      </div>
      <div
        v-else-if="adminNotifyLoaded"
        class="rounded-xl border border-amber-200 bg-amber-50/80 px-3.5 py-2.5 text-xs text-amber-800 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-300"
      >
        {{ t('groupMonitor.wechat.adminRecipientsEmpty') }}
      </div>

      <div class="space-y-3">
        <label class="flex cursor-pointer items-start justify-between gap-4 rounded-xl border border-gray-200/80 p-3.5 dark:border-dark-700">
          <div>
            <div class="text-sm font-medium text-[#1D1D1F] dark:text-white">
              {{ t('groupMonitor.wechat.orderPushLabel') }}
            </div>
            <p class="mt-0.5 text-xs text-[#6E6E73] dark:text-gray-400">
              {{ t('groupMonitor.wechat.orderPushDesc') }}
            </p>
          </div>
          <input
            v-model="adminNotifyForm.orderPushEnabled"
            data-testid="admin-order-push-toggle"
            type="checkbox"
            class="mt-0.5 h-5 w-5 shrink-0 accent-primary-600"
          />
        </label>

        <label class="flex cursor-pointer items-start justify-between gap-4 rounded-xl border border-gray-200/80 p-3.5 dark:border-dark-700">
          <div>
            <div class="text-sm font-medium text-[#1D1D1F] dark:text-white">
              {{ t('groupMonitor.wechat.dailySummaryLabel') }}
            </div>
            <p class="mt-0.5 text-xs text-[#6E6E73] dark:text-gray-400">
              {{ t('groupMonitor.wechat.dailySummaryDesc') }}
            </p>
            <p
              v-if="adminNotify.daily_summary_enabled && adminNotify.next_daily_push"
              class="mt-1 text-[11px] text-primary-600 dark:text-primary-400"
            >
              {{ t('groupMonitor.wechat.nextDailyPush', { time: formatBeijingTime(adminNotify.next_daily_push, true) }) }}
            </p>
          </div>
          <input
            v-model="adminNotifyForm.dailySummaryEnabled"
            data-testid="admin-daily-summary-toggle"
            type="checkbox"
            class="mt-0.5 h-5 w-5 shrink-0 accent-primary-600"
          />
        </label>
      </div>

      <div class="flex flex-wrap items-center justify-end gap-2 pt-1">
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          data-testid="admin-test-order-btn"
          :disabled="adminBusy.testOrder"
          @click="handleTestAdminOrder"
        >
          {{ t('groupMonitor.wechat.sendTestOrder') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          data-testid="admin-send-daily-summary-btn"
          :disabled="adminBusy.sendDaily"
          @click="handleSendAdminDailySummary"
        >
          {{ t('groupMonitor.wechat.sendDailySummaryNow') }}
        </button>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          data-testid="admin-save-notify-btn"
          :disabled="adminBusy.save"
          @click="handleSaveAdminNotify"
        >
          {{ t('groupMonitor.wechat.saveAdminNotify') }}
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import {
  groupMonitorAPI,
  type AdminWeChatPushStatus,
  type GroupMonitorState,
} from '@/api/admin/groupMonitor'
import { extractErrMessage, formatBeijingTime } from './utils'

const DEFAULT_WECHATPAD_URL = 'http://127.0.0.1:18062'

const props = defineProps<{
  state: GroupMonitorState
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const form = reactive({
  url: DEFAULT_WECHATPAD_URL,
  accessToken: '',
  recipient: '',
  enabled: false,
})
const timesText = ref('')
const clearAccessToken = ref(false)
let initialized = false

const busy = reactive({
  save: false,
  verify: false,
  test: false,
})

const adminNotifyLoaded = ref(false)
const adminNotify = reactive<AdminWeChatPushStatus>({
  order_push_enabled: false,
  daily_summary_enabled: false,
  schedule_time: '23:59',
  next_daily_push: 0,
  recipients: [],
})
const adminNotifyForm = reactive({
  orderPushEnabled: false,
  dailySummaryEnabled: false,
})
const adminBusy = reactive({
  save: false,
  testOrder: false,
  sendDaily: false,
})

function applyAdminNotifyStatus(res: AdminWeChatPushStatus) {
  adminNotify.order_push_enabled = res.order_push_enabled
  adminNotify.daily_summary_enabled = res.daily_summary_enabled
  adminNotify.schedule_time = res.schedule_time || '23:59'
  adminNotify.next_daily_push = res.next_daily_push || 0
  adminNotify.recipients = res.recipients || []
  adminNotifyForm.orderPushEnabled = res.order_push_enabled
  adminNotifyForm.dailySummaryEnabled = res.daily_summary_enabled
  adminNotifyLoaded.value = true
}

async function loadAdminNotifyStatus() {
  try {
    const res = await groupMonitorAPI.getAdminWeChatPushStatus()
    applyAdminNotifyStatus(res)
  } catch {
    adminNotifyLoaded.value = true
  }
}

onMounted(() => {
  void loadAdminNotifyStatus()
})

async function handleSaveAdminNotify() {
  adminBusy.save = true
  try {
    const res = await groupMonitorAPI.saveAdminWeChatPushSettings({
      order_push_enabled: adminNotifyForm.orderPushEnabled,
      daily_summary_enabled: adminNotifyForm.dailySummaryEnabled,
    })
    applyAdminNotifyStatus(res)
    appStore.showSuccess(t('groupMonitor.toasts.adminNotifySaved'))
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    adminBusy.save = false
  }
}

async function handleTestAdminOrder() {
  adminBusy.testOrder = true
  try {
    const res = await groupMonitorAPI.testAdminOrderPush()
    appStore.showSuccess(
      t('groupMonitor.toasts.adminTestOrderSent', {
        sent: res.sent_count,
        total: res.total_recipients,
      }),
    )
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    adminBusy.testOrder = false
  }
}

async function handleSendAdminDailySummary() {
  adminBusy.sendDaily = true
  try {
    const res = await groupMonitorAPI.sendAdminDailySummary()
    appStore.showSuccess(
      t('groupMonitor.toasts.adminDailySummarySent', {
        sent: res.sent_count,
        total: res.total_recipients,
      }),
    )
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    adminBusy.sendDaily = false
  }
}

function syncFromState(force = false) {
  if (initialized && !force) return
  const w = props.state.wechat
  form.url = w.url || DEFAULT_WECHATPAD_URL
  form.recipient = w.recipient
  form.enabled = w.enabled
  form.accessToken = ''
  clearAccessToken.value = false
  timesText.value = w.times.join(',')
  initialized = true
}

watch(
  () => props.state.wechat,
  () => syncFromState(false),
  { immediate: true },
)

async function handleSave() {
  busy.save = true
  try {
    const times = timesText.value
      .split(/[,，、\s]+/)
      .map((v) => v.trim())
      .filter(Boolean)
    await groupMonitorAPI.saveWeChat({
      url: form.url,
      access_token: clearAccessToken.value ? '' : form.accessToken,
      clear_access_token: clearAccessToken.value,
      recipient: form.recipient,
      enabled: form.enabled,
      times,
    })
    emit('refresh')
    form.accessToken = ''
    clearAccessToken.value = false
    appStore.showSuccess(t('groupMonitor.toasts.wechatSaved'))
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    busy.save = false
  }
}

async function handleVerify() {
  busy.verify = true
  try {
    const res = await groupMonitorAPI.verifyWeChat()
    const accountLabel = [res?.nick_name, res?.wxid].filter(Boolean).join(' / ')
    if (accountLabel) {
      appStore.showSuccess(t('groupMonitor.toasts.wechatVerifiedAccount', { account: accountLabel }))
    } else {
      appStore.showSuccess(t('groupMonitor.toasts.wechatVerified'))
    }
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    busy.verify = false
  }
}

async function handleTest() {
  const cfg = props.state.wechat
  if (!cfg.recipient) {
    appStore.showError(t('groupMonitor.toasts.wechatRecipientRequired'))
    return
  }
  if (!window.confirm(t('groupMonitor.wechat.testConfirm', { url: cfg.url, recipient: cfg.recipient }))) {
    return
  }
  busy.test = true
  try {
    await groupMonitorAPI.testWeChat(cfg)
    appStore.showSuccess(t('groupMonitor.toasts.wechatTestSent'))
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    busy.test = false
  }
}
</script>
