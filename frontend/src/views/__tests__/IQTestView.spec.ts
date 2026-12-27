import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { createRouter, createMemoryHistory } from 'vue-router'
import IQTestView from '../IQTestView.vue'
import zh from '@/i18n/locales/zh'
import en from '@/i18n/locales/en'
import * as iqTestApi from '@/api/iqTest'
import { useAuthStore } from '@/stores/auth'

vi.mock('@/api/iqTest', () => ({
  getIQTestQuestions: vi.fn(),
  getScheduledIQTests: vi.fn(),
  getMyIQTestKeys: vi.fn(),
  discoverIQTestModels: vi.fn(),
  runLiveIQTest: vi.fn()
}))

const sampleQuestions: iqTestApi.IQTestQuestion[] = [
  {
    id: 'candy_drawer',
    title: '糖果抽屉',
    title_en: 'Candy Drawer',
    summary: '组合推理题',
    summary_en: 'Combinatorics puzzle',
    category: 'reasoning',
    supports_randomized: true,
    has_sandbox: false,
    prompt: '袋中有糖果... 答案：<十进制整数>',
    expected_hint: '整数'
  },
  {
    id: 'neon_gravity_sandbox',
    title: '霓虹引力粒子沙盒',
    title_en: 'Neon Gravity Sandbox',
    summary: 'Canvas 单文件网页',
    summary_en: 'Single-file Canvas app',
    category: 'coding',
    supports_randomized: false,
    has_sandbox: true,
    prompt: '生成 HTML5 Canvas',
    expected_hint: 'HTML'
  }
]

const sampleScheduled: iqTestApi.IQTestScheduledResponse = {
  summary: {
    days: 1,
    active_groups: 1,
    total_checks: 10,
    correct_checks: 9,
    wrong_checks: 1,
    incomplete_count: 0,
    overall_pass_rate: 90,
    avg_ms: 14500,
    latest_checked_at: 1735280000
  },
  question: '糖果原题文本',
  groups: [
    {
      group_id: 1,
      group_name: 'OpenAI-满血分组',
      platform: 'openai',
      model: 'gpt-5.6-sol',
      api: 'responses',
      effort: 'medium',
      enabled: true,
      interval_minutes: 60,
      total: 10,
      correct_count: 9,
      wrong_count: 1,
      incomplete_count: 0,
      pass_rate: 90,
      avg_ms: 14500,
      median_ms: 14000,
      latest_status: 'ok',
      latest_checked_at: 1735280000,
      records: [
        {
          id: 101,
          time: 1735280000,
          model: 'gpt-5.6-sol',
          api: 'responses',
          effort: 'medium',
          status: 'ok',
          expected_answer: '21',
          answer: '21',
          ms: 14000,
          scheduled: true
        }
      ]
    }
  ]
}

function createTestEnv() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const i18n = createI18n({
    legacy: false,
    locale: 'zh',
    fallbackLocale: 'en',
    messages: { zh, en }
  })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/home', component: { template: '<div />' } },
      { path: '/login', component: { template: '<div />' } },
      { path: '/keys', component: { template: '<div />' } },
      { path: '/model-plaza', component: { template: '<div />' } },
      { path: '/dashboard', component: { template: '<div />' } },
      { path: '/iq-tests', component: IQTestView }
    ]
  })
  return { pinia, i18n, router }
}

describe('IQTestView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(iqTestApi.getIQTestQuestions).mockResolvedValue(sampleQuestions)
    vi.mocked(iqTestApi.getScheduledIQTests).mockResolvedValue(sampleScheduled)
  })

  it('renders guest view with questions and switches to scheduled public board', async () => {
    const { pinia, i18n, router } = createTestEnv()
    await router.push('/iq-tests')
    await router.isReady()

    const wrapper = mount(IQTestView, {
      global: {
        plugins: [pinia, i18n, router],
        stubs: {
          AppLayout: { template: '<div class="stub-layout"><slot /></div>' },
          LocaleSwitcher: { template: '<div />' }
        }
      }
    })
    await flushPromises()

    expect(wrapper.text()).toContain('智商检测实验室')
    expect(wrapper.text()).toContain('糖果抽屉')
    expect(wrapper.text()).toContain('去登录并实测')

    // Switch to Scheduled IQ Tests tab
    const tabs = wrapper.findAll('[role="tab"]')
    expect(tabs.length).toBe(2)
    await tabs[1].trigger('click')
    await flushPromises()

    expect(iqTestApi.getScheduledIQTests).toHaveBeenCalledWith(1)
    expect(wrapper.text()).toContain('OpenAI-满血分组')
    expect(wrapper.text()).toContain('90.0%')
  })

  it('loads user keys, discovers models, and renders sandbox iframe on live coding test', async () => {
    const { pinia, i18n, router } = createTestEnv()
    const authStore = useAuthStore()
    authStore.token = 'test-token'
    authStore.user = { id: 1, email: 'test@example.com', role: 'user' } as never

    vi.mocked(iqTestApi.getMyIQTestKeys).mockResolvedValue([
      { id: 7, name: 'My Key', masked_key: 'sk-123••••abcd', group_name: 'OpenAI' }
    ])
    vi.mocked(iqTestApi.discoverIQTestModels).mockResolvedValue(['gpt-5.6-sol'])
    vi.mocked(iqTestApi.runLiveIQTest).mockResolvedValue({
      question_id: 'neon_gravity_sandbox',
      question_title: '霓虹引力粒子沙盒',
      randomized: false,
      prompt: '生成 HTML5 Canvas',
      model: 'gpt-5.6-sol',
      api: 'responses',
      effort: 'medium',
      verdict: 'correct',
      verdict_reason: '已生成完整单文件 Canvas 沙盒',
      expected_answer: 'valid_html5_canvas',
      extracted_answer: '可运行单文件 HTML5 Canvas',
      reply: '<!DOCTYPE html><html><body><canvas></canvas><script>addEventListener("click",()=>{})</script></body></html>',
      sandbox_html: '<!DOCTYPE html><html><body><canvas></canvas><script>addEventListener("click",()=>{})</script></body></html>',
      duration_ms: 8200,
      input_tokens: 120,
      output_tokens: 680,
      tested_at: 1735280123
    })

    await router.push('/iq-tests')
    await router.isReady()

    const wrapper = mount(IQTestView, {
      global: {
        plugins: [pinia, i18n, router],
        stubs: {
          AppLayout: { template: '<div class="stub-layout"><slot /></div>' },
          LocaleSwitcher: { template: '<div />' }
        }
      }
    })
    await flushPromises()

    expect(iqTestApi.getMyIQTestKeys).toHaveBeenCalled()
    expect(iqTestApi.discoverIQTestModels).toHaveBeenCalledWith(7)

    // Select neon_gravity_sandbox radio
    const radios = wrapper.findAll('input[type="radio"]')
    await radios[1].setValue()

    const runBtn = wrapper.find('button.btn-primary')
    await runBtn.trigger('click')
    await flushPromises()

    expect(iqTestApi.runLiveIQTest).toHaveBeenCalledWith(
      expect.objectContaining({
        api_key_id: 7,
        model: 'gpt-5.6-sol',
        question_id: 'neon_gravity_sandbox',
        randomized: false
      })
    )
    const iframe = wrapper.find('iframe')
    expect(iframe.exists()).toBe(true)
    expect(iframe.attributes('sandbox')).toBe('allow-scripts')
  })
})
