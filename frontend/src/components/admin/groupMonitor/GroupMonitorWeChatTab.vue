<template>
  <section class="max-w-2xl">
    <form
      class="card space-y-5 p-6"
      @submit.prevent="handleSave"
    >
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-base font-bold text-[#1D1D1F]">
            {{ t('groupMonitor.wechat.title') }}
          </h2>
          <p class="mt-0.5 text-xs text-[#6E6E73]">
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
            maxlength="80"
            class="input mt-1.5 w-full"
            :placeholder="t('groupMonitor.wechat.recipientPlaceholder')"
          />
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

      <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
        {{ t('groupMonitor.wechat.urlLabel') }}
        <input
          v-model.trim="form.url"
          type="url"
          required
          class="input mt-1.5 w-full"
          placeholder="https://wechat-selkies:3001"
        />
      </label>

      <div class="grid gap-4 sm:grid-cols-2">
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.wechat.usernameLabel') }}
          <input v-model.trim="form.username" required class="input mt-1.5 w-full" />
        </label>
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          {{ t('groupMonitor.wechat.passwordLabel') }}
          <input
            v-model="form.password"
            type="password"
            class="input mt-1.5 w-full"
            :placeholder="
              state.wechat.has_password
                ? t('groupMonitor.wechat.passwordKeepHint')
                : t('groupMonitor.wechat.passwordPlaceholder')
            "
          />
        </label>
      </div>

      <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
        {{ t('groupMonitor.wechat.caPemLabel') }}
        <textarea
          v-model="caPem"
          rows="3"
          class="input mt-1.5 w-full font-mono text-xs"
          :placeholder="
            state.wechat.has_ca_pem
              ? t('groupMonitor.wechat.caPemKeepHint')
              : t('groupMonitor.wechat.caPemPlaceholder')
          "
        />
      </label>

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
  </section>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { groupMonitorAPI, type GroupMonitorState } from '@/api/admin/groupMonitor'
import { extractErrMessage, formatBeijingTime } from './utils'

const props = defineProps<{
  state: GroupMonitorState
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const form = reactive({
  url: 'https://wechat-selkies:3001',
  username: '',
  password: '',
  recipient: '',
  enabled: false,
})
const timesText = ref('')
const caPem = ref('')
let initialized = false

const busy = reactive({
  save: false,
  verify: false,
  test: false,
})

function syncFromState(force = false) {
  if (initialized && !force) return
  const w = props.state.wechat
  form.url = w.url || 'https://wechat-selkies:3001'
  form.username = w.username
  form.recipient = w.recipient
  form.enabled = w.enabled
  form.password = ''
  timesText.value = w.times.join(',')
  caPem.value = ''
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
    const body: Parameters<typeof groupMonitorAPI.saveWeChat>[0] = {
      url: form.url,
      username: form.username,
      password: form.password,
      recipient: form.recipient,
      enabled: form.enabled,
      times,
    }
    if (caPem.value.trim()) {
      body.ca_pem = caPem.value.trim()
    }
    await groupMonitorAPI.saveWeChat(body)
    emit('refresh')
    form.password = ''
    caPem.value = ''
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
    await groupMonitorAPI.verifyWeChat()
    appStore.showSuccess(t('groupMonitor.toasts.wechatVerified'))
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
