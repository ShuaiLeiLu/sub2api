import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import type { UserMonitorView } from '@/api/channelMonitor'
import MonitorCard from '../monitor/MonitorCard.vue'
import MonitorCardGrid from '../monitor/MonitorCardGrid.vue'

vi.mock('@/utils/featureFlags', () => ({
  isChannelMonitorQuotaVisible: () => false,
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key), te: () => true }),
  }
})

function makeItem(overrides: Partial<UserMonitorView> = {}): UserMonitorView {
  return {
    id: 1,
    name: 'OpenAI - 特惠分组',
    provider: 'openai',
    group_name: 'OpenAI - 特惠分组',
    rate_multiplier: 0.1,
    primary_model: 'gpt-6.3-astra',
    primary_status: 'operational',
    primary_latency_ms: 1074,
    primary_ping_latency_ms: 0,
    availability_7d: 99.89,
    cache_rate_7d: 89.4,
    extra_models: [],
    timeline: [],
    iq_test: {
      interval_minutes: 60,
      latest: {
        id: 10,
        time: 1735264800,
        model: 'gpt-6.3-astra',
        expected: '21',
        answer: '21',
        status: 'full',
        raw_status: 'ok',
        ms: 1400,
        reasoning: '推理过程',
        full_reply: '答案：21',
      },
      slots: Array.from({ length: 24 }, (_, idx) => ({
        hour_start: 1735178400 + idx * 3600,
        status: idx === 23 ? 'full' : 'pending',
        record: idx === 23
          ? {
              id: 10,
              time: 1735264800,
              model: 'gpt-6.3-astra',
              expected: '21',
              answer: '21',
              status: 'full',
              raw_status: 'ok',
              ms: 1400,
              reasoning: '推理过程',
              full_reply: '答案：21',
            }
          : null,
      })),
    },
    ...overrides,
  }
}

describe('MonitorCard active-probe UI and embedded IQ trajectory', () => {
  it('renders 3-column metrics, rate multiplier, cache ratio, and emits iqClick on reasoning click', async () => {
    const item = makeItem()
    const wrapper = mount(MonitorCard, {
      props: {
        item,
        window: '7d',
        availabilityValue: 99.89,
        cacheRateValue: 89.4,
        countdownSeconds: 45,
      },
    })

    expect(wrapper.text()).toContain('1074')
    expect(wrapper.text()).toContain('99.89%')
    expect(wrapper.text()).toContain('89.4%')
    expect(wrapper.text()).toContain('0.1')
    expect(wrapper.text()).toContain('channelStatus.iq.title')
    expect(wrapper.text()).toContain('channelStatus.iq.viewLatestReasoning')

    const buttons = wrapper.findAll('button')
    const reasoningBtn = buttons.find((b) => b.text().includes('channelStatus.iq.viewLatestReasoning'))
    expect(reasoningBtn).toBeDefined()
    await reasoningBtn!.trigger('click')
    expect(wrapper.emitted('iqClick')).toHaveLength(1)
    expect(wrapper.emitted('iqClick')![0][0]).toMatchObject({ id: 10, answer: '21' })
  })

  it('groups cards by provider family and filters by clicking family pill', async () => {
    const items = [
      makeItem({ id: 1, provider: 'openai', name: 'OpenAI Group', primary_status: 'operational' }),
      makeItem({ id: 2, provider: 'deepseek', name: 'DeepSeek Group', primary_status: 'error', iq_test: null }),
    ]
    const wrapper = mount(MonitorCardGrid, {
      props: {
        items,
        window: '7d',
        countdownSeconds: 30,
        loading: false,
        detailCache: {},
      },
    })

    expect(wrapper.text()).toContain('1/2')
    expect(wrapper.text()).toContain('OpenAI Group')
    expect(wrapper.text()).toContain('DeepSeek Group')

    const deepseekPill = wrapper.findAll('button').find((b) => b.text().includes('monitorCommon.providers.deepseek'))
    expect(deepseekPill).toBeDefined()
    await deepseekPill!.trigger('click')

    expect(wrapper.text()).not.toContain('OpenAI Group')
    expect(wrapper.text()).toContain('DeepSeek Group')
  })

  it('keeps provider-section grouping first and sorts cards inside each provider by group_sort_order', () => {
    const items = [
      makeItem({ id: 1, provider: 'openai', name: 'OpenAI Third', group_id: 30, group_sort_order: 30 }),
      makeItem({ id: 2, provider: 'deepseek', name: 'DeepSeek Second', group_id: 22, group_sort_order: 20, iq_test: null }),
      makeItem({ id: 3, provider: 'openai', name: 'OpenAI Unmatched', group_id: null, group_sort_order: null }),
      makeItem({ id: 4, provider: 'openai', name: 'OpenAI First', group_id: 10, group_sort_order: 10 }),
      makeItem({ id: 5, provider: 'deepseek', name: 'DeepSeek First', group_id: 12, group_sort_order: 5, iq_test: null }),
      makeItem({ id: 6, provider: 'openai', name: 'OpenAI Second', group_id: 20, group_sort_order: 20 }),
    ]
    const wrapper = mount(MonitorCardGrid, {
      props: {
        items,
        window: '7d',
        countdownSeconds: 30,
        loading: false,
        detailCache: {},
      },
    })

    const sections = wrapper.findAll('section')
    expect(sections).toHaveLength(2)

    // First section: OpenAI, sorted by group_sort_order ASC with unmatched at end
    const openaiTitles = sections[0].findAll('article').map((a) => a.find('.truncate.font-bold').text())
    expect(openaiTitles).toEqual(['OpenAI First', 'OpenAI Second', 'OpenAI Third', 'OpenAI Unmatched'])

    // Second section: DeepSeek, sorted by group_sort_order ASC
    const deepseekTitles = sections[1].findAll('article').map((a) => a.find('.truncate.font-bold').text())
    expect(deepseekTitles).toEqual(['DeepSeek First', 'DeepSeek Second'])
  })
})
