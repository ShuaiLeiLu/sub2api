/**
 * IQ Test API (Live IQ Test Lab + Scheduled IQ Tests Public Board)
 */

import { apiClient } from './client'

export interface IQTestQuestion {
  id: string
  title: string
  title_en: string
  summary: string
  summary_en: string
  category: 'reasoning' | 'planning' | 'combinatorics' | 'instruction' | 'coding' | string
  supports_randomized: boolean
  has_sandbox: boolean
  prompt: string
  expected_hint: string
}

export interface IQTestUserKey {
  id: number
  name: string
  masked_key: string
  group_id?: number | null
  group_name?: string
  platform?: string
}

export interface IQTestRunRequest {
  api_key_id: number
  model: string
  api: 'responses' | 'chat'
  effort: 'auto' | 'low' | 'medium' | 'high' | 'xhigh'
  question_id: string
  randomized: boolean
}

export interface IQTestRunResult {
  question_id: string
  question_title: string
  randomized: boolean
  prompt: string
  model: string
  api: string
  effort: string
  verdict: 'correct' | 'wrong' | 'incomplete'
  verdict_reason: string
  expected_answer: string
  extracted_answer: string
  reply: string
  reasoning?: string
  sandbox_html?: string
  duration_ms: number
  input_tokens?: number
  output_tokens?: number
  tested_at: number
}

export interface IQTestScheduledRecord {
  id: number
  time: number
  model: string
  api: string
  effort?: string | null
  status: 'ok' | 'degraded' | 'error'
  expected_answer: string
  answer: string
  ms: number
  scheduled: boolean
}

export interface IQTestScheduledGroup {
  group_id: number
  group_name: string
  platform: string
  model: string
  api: string
  effort: string
  enabled: boolean
  interval_minutes: number
  total: number
  correct_count: number
  wrong_count: number
  incomplete_count: number
  pass_rate: number | null
  avg_ms: number
  median_ms: number
  latest_status: string
  latest_checked_at: number
  records: IQTestScheduledRecord[]
}

export interface IQTestScheduledSummary {
  days: number
  active_groups: number
  total_checks: number
  correct_checks: number
  wrong_checks: number
  incomplete_count: number
  overall_pass_rate: number | null
  avg_ms: number
  latest_checked_at: number
}

export interface IQTestScheduledResponse {
  summary: IQTestScheduledSummary
  question: string
  groups: IQTestScheduledGroup[]
}

export async function getIQTestQuestions(): Promise<IQTestQuestion[]> {
  const { data } = await apiClient.get<{ questions: IQTestQuestion[] }>('/iq-tests/questions')
  return data.questions ?? []
}

export async function getScheduledIQTests(days: 1 | 7 | 30 = 1): Promise<IQTestScheduledResponse> {
  const { data } = await apiClient.get<IQTestScheduledResponse>('/iq-tests/scheduled', {
    params: { days }
  })
  return data
}

export async function getMyIQTestKeys(): Promise<IQTestUserKey[]> {
  const { data } = await apiClient.get<{ keys: IQTestUserKey[] }>('/iq-tests/my-keys')
  return data.keys ?? []
}

export async function discoverIQTestModels(keyId: number): Promise<string[]> {
  const { data } = await apiClient.get<{ models: string[] }>(`/iq-tests/keys/${keyId}/models`)
  return data.models ?? []
}

export async function runLiveIQTest(payload: IQTestRunRequest): Promise<IQTestRunResult> {
  const { data } = await apiClient.post<IQTestRunResult>('/iq-tests/run', payload, {
    timeout: 165000
  })
  return data
}

export const iqTestAPI = {
  getIQTestQuestions,
  getScheduledIQTests,
  getMyIQTestKeys,
  discoverIQTestModels,
  runLiveIQTest
}

export default iqTestAPI
