import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import GroupMonitorWeChatTab from '../GroupMonitorWeChatTab.vue'

const { saveWeChat, verifyWeChat, testWeChat, showSuccess, showError } = vi.hoisted(() => ({
  saveWeChat: vi.fn(),
  verifyWeChat: vi.fn(),
  testWeChat: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin/groupMonitor', () => ({
  groupMonitorAPI: {
    saveWeChat,
    verifyWeChat,
    testWeChat,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${JSON.stringify(params)}` : key,
  }),
}))

function createState(wechatOverrides: Record<string, unknown> = {}) {
  return {
    groups: [],
    records: [],
    page: 1,
    total: 0,
    stats: { days: 1, total: { ok: 0, degraded: 0, error: 0, valid: 0, rate: null }, groups: {} },
    wechat: {
      url: 'http://127.0.0.1:18062',
      recipient: '99999@chatroom',
      enabled: true,
      times: ['09:05', '10:05'],
      has_access_token: true,
      ...wechatOverrides,
    },
    next_push: 0,
    latest_batch: null,
    plaza: { enabled: false, synced: 0, running: false, report: null },
    probe_sync: { enabled: false, synced: 0, running: false, report: null },
    question: '',
  } as any
}

describe('GroupMonitorWeChatTab (WeChatPadPro)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('saves WeChatPadPro URL, optional token, clear_access_token, recipient, and times', async () => {
    saveWeChat.mockResolvedValue(true)
    const wrapper = mount(GroupMonitorWeChatTab, {
      props: { state: createState() },
    })

    const urlInput = wrapper.get<HTMLInputElement>('input[type="url"]')
    expect(urlInput.element.value).toBe('http://127.0.0.1:18062')

    const tokenInput = wrapper.get<HTMLInputElement>('#group-monitor-wechat-token')
    await tokenInput.setValue('acct-01')

    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(saveWeChat).toHaveBeenCalledWith({
      url: 'http://127.0.0.1:18062',
      access_token: 'acct-01',
      clear_access_token: false,
      recipient: '99999@chatroom',
      enabled: true,
      times: ['09:05', '10:05'],
    })
    expect(wrapper.emitted('refresh')).toHaveLength(1)
    expect(showSuccess).toHaveBeenCalledWith('groupMonitor.toasts.wechatSaved')
  })

  it('supports clearing a previously saved access token', async () => {
    saveWeChat.mockResolvedValue(true)
    const wrapper = mount(GroupMonitorWeChatTab, {
      props: { state: createState({ has_access_token: true }) },
    })

    const checkboxes = wrapper.findAll<HTMLInputElement>('input[type="checkbox"]')
    expect(checkboxes.length).toBe(2)
    await checkboxes[1].setValue(true)

    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(saveWeChat).toHaveBeenCalledWith({
      url: 'http://127.0.0.1:18062',
      access_token: '',
      clear_access_token: true,
      recipient: '99999@chatroom',
      enabled: true,
      times: ['09:05', '10:05'],
    })
  })

  it('displays online account info when verifyWeChat succeeds', async () => {
    verifyWeChat.mockResolvedValue({
      online: true,
      wxid: 'wxid_bot01',
      nick_name: '监控机器人',
      login_state: 'online',
    })
    const wrapper = mount(GroupMonitorWeChatTab, {
      props: { state: createState() },
    })

    const verifyBtn = wrapper
      .findAll('button')
      .find((b) => b.text().includes('groupMonitor.actions.verifyConnection'))!
    await verifyBtn.trigger('click')
    await flushPromises()

    expect(verifyWeChat).toHaveBeenCalledTimes(1)
    expect(showSuccess).toHaveBeenCalledWith(
      'groupMonitor.toasts.wechatVerifiedAccount:{"account":"监控机器人 / wxid_bot01"}',
    )
  })
})
