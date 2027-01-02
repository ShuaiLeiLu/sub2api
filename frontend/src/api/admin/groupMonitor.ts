import { apiClient } from '../client'

export interface GroupMonitorOptions {
  enabled: boolean
  minutes: number
  model: string
  api: 'responses' | 'chat'
  effort: 'auto' | 'low' | 'medium' | 'high' | 'xhigh'
  start_hour: number
  end_hour: number
  next: number
}

export interface GroupMonitorGroup {
  id: number
  name: string
  platform: string
  key_id: number | null
  options: GroupMonitorOptions
  running: boolean
}

export interface GroupMonitorRecord {
  id: number
  group: number
  name: string
  time: number
  model: string
  api: string
  effort: string | null
  scheduled: boolean
  status: 'ok' | 'degraded' | 'error'
  answer: string
  ms: number
  push: string
}

export interface GroupMonitorCounts {
  ok: number
  degraded: number
  error: number
  valid: number
  rate: number | null
}

export interface GroupMonitorStats {
  days: number
  total: GroupMonitorCounts
  groups: Record<number, { counts: GroupMonitorCounts; latest: GroupMonitorRecord }>
}

export interface GroupMonitorWeChatPublic {
  url: string
  recipient: string
  enabled: boolean
  times: string[]
  has_access_token: boolean
}

export interface GroupMonitorWeChatVerifyResult {
  online: boolean
  wxid?: string
  nick_name?: string
  login_state?: string
}

export interface AdminWeChatRecipientView {
  user_id: number
  email: string
  username?: string
  wechat_name?: string
  wxid_masked: string
}

export interface AdminWeChatPushStatus {
  order_push_enabled: boolean
  daily_summary_enabled: boolean
  schedule_time: string
  next_daily_push: number
  recipients: AdminWeChatRecipientView[]
}

export interface AdminWeChatDailySummaryStats {
  date: string
  requests: number
  total_tokens: number
  active_users: number
  actual_cost: number
  account_cost: number
  standard_cost: number
  net_profit: number
  order_count: number
  order_amounts: Record<string, number>
  order_credited_usd: number
}

export interface AdminWeChatPushSendResult {
  sent_count: number
  total_recipients: number
  summary?: AdminWeChatDailySummaryStats
}

export interface GroupMonitorLatestBatch {
  started: number
  count: number
  status: string
}

export interface GroupMonitorPlazaModelItem {
  platform: string
  model: string
}

export interface GroupMonitorPlazaGroupSource {
  id: number
  name: string
  platform: string
  source: string
  count: number
  error: string | null
}

export interface GroupMonitorPlazaChannelSync {
  id: number
  name: string
  action: 'unchanged' | 'update' | 'split' | 'create' | 'skip'
  groups: GroupMonitorPlazaGroupSource[]
  existing: number
  final_count: number
  added: GroupMonitorPlazaModelItem[]
  removed: GroupMonitorPlazaModelItem[]
  updated: boolean
  error: string | null
}

export interface GroupMonitorPlazaUnboundGroup {
  id: number
  name: string
  platform: string
  reason: string
}

export interface GroupMonitorPlazaReport {
  time: number
  dry_run: boolean
  scheduled: boolean
  synced_channels: number
  created_channels: number
  added_models: number
  removed_models: number
  channels: GroupMonitorPlazaChannelSync[]
  unbound_groups: GroupMonitorPlazaUnboundGroup[]
  errors: string[]
}

export interface GroupMonitorProbeSyncItem {
  monitor_id: number
  group_id: number
  group_name: string
  monitor_name: string
  platform: string
  provider: string
  action: 'create' | 'update' | 'delete' | 'unchanged' | 'skip'
  source: string
  prev_model?: string
  model?: string
  locked_fields: string[]
  changed: string[]
  updated: boolean
  error?: string | null
}

export interface GroupMonitorProbeSyncSkipped {
  group_id: number
  group_name: string
  platform: string
  reason: string
}

export interface GroupMonitorProbeSyncReport {
  time: number
  dry_run: boolean
  scheduled: boolean
  created_count: number
  updated_count: number
  deleted_count: number
  unchanged_count: number
  skipped_count: number
  items: GroupMonitorProbeSyncItem[]
  skipped_groups: GroupMonitorProbeSyncSkipped[]
  errors: string[]
}

export interface GroupMonitorState {
  groups: GroupMonitorGroup[]
  records: GroupMonitorRecord[]
  page: number
  total: number
  stats: GroupMonitorStats
  wechat: GroupMonitorWeChatPublic
  next_push: number
  latest_batch: GroupMonitorLatestBatch | null
  plaza: {
    enabled: boolean
    synced: number
    running: boolean
    report: GroupMonitorPlazaReport | null
  }
  probe_sync: {
    enabled: boolean
    synced: number
    running: boolean
    report: GroupMonitorProbeSyncReport | null
  }
  question: string
}

export interface GroupMonitorProvisionResult {
  created: number
  skipped: number
  names: string[]
}

export async function getState(params: {
  days?: number
  group?: number | ''
  status?: string
  page?: number
}): Promise<GroupMonitorState> {
  const query: Record<string, any> = {}
  if (params.days) query.days = params.days
  if (params.group) query.group = params.group
  if (params.status) query.status = params.status
  if (params.page) query.page = params.page
  const { data } = await apiClient.get<GroupMonitorState>('/admin/group-monitor/state', {
    params: query,
  })
  return data
}

export async function provisionKeys(): Promise<GroupMonitorProvisionResult> {
  const { data } = await apiClient.post<GroupMonitorProvisionResult>('/admin/group-monitor/provision-keys', {})
  return data
}

export async function configureGroup(
  id: number,
  body: {
    enabled: boolean
    minutes: number
    model: string
    api: string
    effort: string
    start_hour: number
    end_hour: number
  },
): Promise<boolean> {
  const { data } = await apiClient.put<boolean>(`/admin/group-monitor/groups/${id}`, body)
  return data
}

export async function getGroupModels(id: number): Promise<string[]> {
  const { data } = await apiClient.get<string[]>(`/admin/group-monitor/groups/${id}/models`)
  return data
}

export async function runGroup(id: number): Promise<boolean> {
  const { data } = await apiClient.post<boolean>(`/admin/group-monitor/groups/${id}/run`, {})
  return data
}

export async function runBatch(ids: number[]): Promise<boolean> {
  const { data } = await apiClient.post<boolean>('/admin/group-monitor/batch/run', { ids })
  return data
}

export async function plazaPreview(): Promise<GroupMonitorPlazaReport> {
  const { data } = await apiClient.post<GroupMonitorPlazaReport>('/admin/group-monitor/plaza/preview', {})
  return data
}

export async function plazaSync(): Promise<GroupMonitorPlazaReport> {
  const { data } = await apiClient.post<GroupMonitorPlazaReport>('/admin/group-monitor/plaza/sync', {})
  return data
}

export async function savePlazaSettings(enabled: boolean): Promise<boolean> {
  const { data } = await apiClient.put<boolean>('/admin/group-monitor/plaza/settings', { enabled })
  return data
}

export async function probeSyncPreview(): Promise<GroupMonitorProbeSyncReport> {
  const { data } = await apiClient.post<GroupMonitorProbeSyncReport>('/admin/group-monitor/probe-sync/preview', {})
  return data
}

export async function probeSyncRun(): Promise<GroupMonitorProbeSyncReport> {
  const { data } = await apiClient.post<GroupMonitorProbeSyncReport>('/admin/group-monitor/probe-sync/sync', {})
  return data
}

export async function saveProbeSyncSettings(enabled: boolean): Promise<boolean> {
  const { data } = await apiClient.put<boolean>('/admin/group-monitor/probe-sync/settings', { enabled })
  return data
}

export async function saveWeChat(body: {
  url: string
  access_token: string
  clear_access_token?: boolean
  recipient: string
  enabled: boolean
  times: string[]
}): Promise<boolean> {
  const { data } = await apiClient.put<boolean>('/admin/group-monitor/wechat', body)
  return data
}

export async function verifyWeChat(): Promise<GroupMonitorWeChatVerifyResult> {
  const { data } = await apiClient.post<GroupMonitorWeChatVerifyResult>('/admin/group-monitor/wechat/verify', {})
  return data
}

export async function testWeChat(snapshot: GroupMonitorWeChatPublic): Promise<boolean> {
  const { data } = await apiClient.post<boolean>('/admin/group-monitor/wechat/test', snapshot)
  return data
}

export async function getAdminWeChatPushStatus(): Promise<AdminWeChatPushStatus> {
  const { data } = await apiClient.get<AdminWeChatPushStatus>('/admin/group-monitor/wechat/admin-notify')
  return data
}

export async function saveAdminWeChatPushSettings(body: {
  order_push_enabled: boolean
  daily_summary_enabled: boolean
}): Promise<AdminWeChatPushStatus> {
  const { data } = await apiClient.put<AdminWeChatPushStatus>('/admin/group-monitor/wechat/admin-notify', body)
  return data
}

export async function testAdminOrderPush(): Promise<AdminWeChatPushSendResult> {
  const { data } = await apiClient.post<AdminWeChatPushSendResult>('/admin/group-monitor/wechat/admin-notify/test-order', {})
  return data
}

export async function sendAdminDailySummary(): Promise<AdminWeChatPushSendResult> {
  const { data } = await apiClient.post<AdminWeChatPushSendResult>(
    '/admin/group-monitor/wechat/admin-notify/send-daily-summary',
    {},
  )
  return data
}

export const groupMonitorAPI = {
  getState,
  provisionKeys,
  configureGroup,
  getGroupModels,
  runGroup,
  runBatch,
  plazaPreview,
  plazaSync,
  savePlazaSettings,
  probeSyncPreview,
  probeSyncRun,
  saveProbeSyncSettings,
  saveWeChat,
  verifyWeChat,
  testWeChat,
  getAdminWeChatPushStatus,
  saveAdminWeChatPushSettings,
  testAdminOrderPush,
  sendAdminDailySummary,
}

export default groupMonitorAPI
