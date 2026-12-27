<template>
  <AppLayout>
    <div class="w-full min-w-0 space-y-6 pb-8">
      <header class="card p-5 sm:p-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-0">
            <h1 class="flex items-center gap-2.5 text-xl font-bold tracking-tight text-[#1D1D1F]">
              <span class="module-tile module-tile-md bg-[#FF375F]">
                <Icon name="chart" size="sm" class="text-white" />
              </span>
              {{ t('admin.groupMonitor.title') }}
            </h1>
            <p class="mt-1.5 text-xs text-[#6E6E73]">
              {{ t('admin.groupMonitor.description') }}
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <select
              v-if="activeTab === 'groups' || activeTab === 'history'"
              v-model.number="days"
              class="input h-9 w-32 py-1 text-xs"
              @change="onPeriodChange"
            >
              <option :value="1">{{ t('groupMonitor.periods.day1') }}</option>
              <option :value="7">{{ t('groupMonitor.periods.day7') }}</option>
              <option :value="30">{{ t('groupMonitor.periods.day30') }}</option>
              <option :value="90">{{ t('groupMonitor.periods.day90') }}</option>
            </select>
            <button
              type="button"
              class="btn btn-tinted btn-sm"
              :disabled="provisioning"
              @click="handleProvisionKeys"
            >
              {{
                provisioning
                  ? t('groupMonitor.actions.provisioning')
                  : t('groupMonitor.actions.provisionKeys')
              }}
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="loading"
              @click="refresh(true)"
            >
              {{ t('groupMonitor.actions.refresh') }}
            </button>
          </div>
        </div>

        <div class="mt-4 overflow-x-auto border-t border-black/[0.08] pt-4">
          <div class="tabs inline-flex flex-nowrap gap-1" role="tablist">
            <button
              v-for="tab in tabs"
              :key="tab.key"
              type="button"
              role="tab"
              class="tab"
              :class="activeTab === tab.key ? 'tab-active' : ''"
              :aria-selected="activeTab === tab.key"
              @click="activeTab = tab.key"
            >
              {{ t(tab.labelKey) }}
            </button>
          </div>
        </div>
      </header>

      <GroupMonitorGroupsTab
        v-if="activeTab === 'groups' && state"
        :state="state"
        @refresh="refresh()"
        @open-group-history="openGroupHistory"
        @select-record="detailRecord = $event"
      />

      <GroupMonitorHistoryTab
        v-if="activeTab === 'history' && state"
        :state="state"
        :history-group="historyGroup"
        :history-status="historyStatus"
        :page="page"
        @update:history-group="onHistoryGroupChange"
        @update:history-status="onHistoryStatusChange"
        @change-page="changePage"
        @select-record="detailRecord = $event"
      />

      <GroupMonitorPlazaTab
        v-if="activeTab === 'plaza' && state"
        :state="state"
        @refresh="refresh()"
      />

      <GroupMonitorProbeSyncTab
        v-if="activeTab === 'probeSync' && state"
        :state="state"
        @refresh="refresh()"
      />

      <GroupMonitorWeChatTab
        v-if="activeTab === 'wechat' && state"
        :state="state"
        @refresh="refresh()"
      />

      <GroupMonitorRecordModal :record="detailRecord" @close="detailRecord = null" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import GroupMonitorGroupsTab from '@/components/admin/groupMonitor/GroupMonitorGroupsTab.vue'
import GroupMonitorHistoryTab from '@/components/admin/groupMonitor/GroupMonitorHistoryTab.vue'
import GroupMonitorPlazaTab from '@/components/admin/groupMonitor/GroupMonitorPlazaTab.vue'
import GroupMonitorProbeSyncTab from '@/components/admin/groupMonitor/GroupMonitorProbeSyncTab.vue'
import GroupMonitorWeChatTab from '@/components/admin/groupMonitor/GroupMonitorWeChatTab.vue'
import GroupMonitorRecordModal from '@/components/admin/groupMonitor/GroupMonitorRecordModal.vue'
import { extractErrMessage } from '@/components/admin/groupMonitor/utils'
import { useAppStore } from '@/stores/app'
import {
  groupMonitorAPI,
  type GroupMonitorRecord,
  type GroupMonitorState,
} from '@/api/admin/groupMonitor'

const { t } = useI18n()
const appStore = useAppStore()

const tabs = [
  { key: 'groups', labelKey: 'groupMonitor.tabs.groups' },
  { key: 'history', labelKey: 'groupMonitor.tabs.history' },
  { key: 'plaza', labelKey: 'groupMonitor.tabs.plaza' },
  { key: 'probeSync', labelKey: 'groupMonitor.tabs.probeSync' },
  { key: 'wechat', labelKey: 'groupMonitor.tabs.wechat' },
] as const

const activeTab = ref<'groups' | 'history' | 'plaza' | 'probeSync' | 'wechat'>('groups')
const state = ref<GroupMonitorState | null>(null)
const loading = ref(false)
const provisioning = ref(false)
const days = ref(1)
const page = ref(0)
const historyGroup = ref<number | ''>('')
const historyStatus = ref('')
const detailRecord = ref<GroupMonitorRecord | null>(null)

async function refresh(showErr = false) {
  loading.value = true
  try {
    const res = await groupMonitorAPI.getState({
      days: days.value,
      group: historyGroup.value,
      status: historyStatus.value,
      page: page.value,
    })
    state.value = res
    page.value = res.page
  } catch (e: any) {
    if (showErr) {
      appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
    }
  } finally {
    loading.value = false
  }
}

function onPeriodChange() {
  page.value = 0
  refresh(true)
}

function onHistoryGroupChange(val: number | '') {
  historyGroup.value = val
  page.value = 0
  refresh(true)
}

function onHistoryStatusChange(val: string) {
  historyStatus.value = val
  page.value = 0
  refresh(true)
}

function changePage(next: number) {
  page.value = next
  refresh(true)
}

function openGroupHistory(id: number) {
  historyGroup.value = id
  historyStatus.value = ''
  page.value = 0
  activeTab.value = 'history'
  refresh(true)
}

async function handleProvisionKeys() {
  provisioning.value = true
  try {
    const res = await groupMonitorAPI.provisionKeys()
    await refresh()
    appStore.showSuccess(
      res.created > 0
        ? t('groupMonitor.toasts.provisionCreated', { count: res.created })
        : t('groupMonitor.toasts.provisionAllReady'),
    )
  } catch (e: any) {
    appStore.showError(extractErrMessage(e, t('groupMonitor.toasts.operationFailed')))
  } finally {
    provisioning.value = false
  }
}

let timer: number | undefined
onMounted(() => {
  refresh(true)
  timer = window.setInterval(() => {
    if (
      !document.hidden &&
      (state.value?.groups.some((g) => g.running) ||
        state.value?.plaza.running ||
        state.value?.probe_sync?.running)
    ) {
      refresh(false)
    }
  }, 4000)
})
onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})
</script>
