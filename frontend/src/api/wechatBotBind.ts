import { apiClient } from './client'

export interface WeChatBotBindingStatus {
  bound: boolean
  wxid_masked?: string
  wechat_name?: string
  bound_at?: string | null
}

export interface WeChatBotBindPreview {
  code: string
  wxid_masked: string
  wechat_name: string
  expires_in: number
  current_user_bound: boolean
  current_user_wxid_masked?: string
  current_user_wechat_name?: string
  same_binding: boolean
  wxid_bound_to_other: boolean
}

export const wechatBotBindAPI = {
  async getMyBinding(): Promise<WeChatBotBindingStatus> {
    const { data } = await apiClient.get<WeChatBotBindingStatus>('/user/wechat-bot/binding')
    return data
  },

  async unbind(): Promise<{ unbound: boolean }> {
    const { data } = await apiClient.delete<{ unbound: boolean }>('/user/wechat-bot/binding')
    return data
  },

  async preview(code: string): Promise<WeChatBotBindPreview> {
    const { data } = await apiClient.get<WeChatBotBindPreview>('/user/wechat-bot/bind-preview', {
      params: { code }
    })
    return data
  },

  async confirm(code: string): Promise<WeChatBotBindingStatus> {
    const { data } = await apiClient.post<WeChatBotBindingStatus>('/user/wechat-bot/bind-confirm', {
      code
    })
    return data
  }
}
