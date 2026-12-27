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
  username: string
  recipient: string
  enabled: boolean
  times: string[]
  has_password: boolean
  has_ca_pem: boolean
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

export async function saveWeChat(body: {
  url: string
  username: string
  password: string
  ca_pem?: string
  recipient: string
  enabled: boolean
  times: string[]
}): Promise<boolean> {
  const { data } = await apiClient.put<boolean>('/admin/group-monitor/wechat', body)
  return data
}

export async function verifyWeChat(): Promise<boolean> {
  const { data } = await apiClient.post<boolean>('/admin/group-monitor/wechat/verify', {})
  return data
}

export async function testWeChat(snapshot: GroupMonitorWeChatPublic): Promise<boolean> {
  const { data } = await apiClient.post<boolean>('/admin/group-monitor/wechat/test', snapshot)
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
  saveWeChat,
  verifyWeChat,
  testWeChat,
}

export default groupMonitorAPI
