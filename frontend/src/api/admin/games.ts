import { apiClient } from '../client'

export interface GameEngineStatus {
  running: boolean
  managed: boolean
  instance_id: string
  endpoint: string
}

export interface GamePrize {
  id: number
  name: string
  category: string
  description: string
  cost: number
  stock: number | null
  active: boolean
  version: number
}

export interface GamePrizeCatalog {
  balance: number | null
  prizes: GamePrize[]
}

export interface GameRewardOrder {
  id: number
  user_id: number
  name: string
  category: string
  cost: number
  created_at: string
  fulfilled_at: string | null
  code?: string
}

export interface GameRewardOrdersPage {
  orders: GameRewardOrder[]
  more: boolean
}

export interface GamePointUser {
  id: number
  name: string | null
  balance: string
}

export interface GamePointUsersPage {
  users: GamePointUser[]
  more: boolean
}

export interface GamePointAdjustment {
  admin_id: number
  delta: number
  reason: string
  balance: string
  created_at: string
}

export interface GameScoreReviewPlayer {
  id: string
  name: string
  won: boolean
}

export interface GameScoreReview {
  id: string
  game: string
  room: string | null
  finishedAt: number
  seconds: number
  players: GameScoreReviewPlayer[]
  reasons: string[]
  evidence: {
    repeatPairs?: Array<{ winner: string; opponent: string; matches: number }>
    winBursts?: Array<{ winner: string; matches: number }>
  } | null
  approved: boolean | null
}

export interface GamePrizeSavePayload {
  id?: number | null
  version?: number | null
  name: string
  category: string
  description: string
  cost: number
  stock: number | null
  active: boolean
  codes?: string[]
}

const gamesAdminAPI = {
  async engineStatus(): Promise<GameEngineStatus> {
    const { data } = await apiClient.get<GameEngineStatus>('/admin/games/engine/status')
    return data
  },
  async getPointRules(): Promise<Record<string, number>> {
    const { data } = await apiClient.get<Record<string, number>>('/admin/games/points/rules')
    return data
  },
  async savePointRule(game: string, points: number): Promise<{ ok: boolean }> {
    const { data } = await apiClient.post<{ ok: boolean }>('/admin/games/points/rules', {
      game,
      points
    })
    return data
  },
  async listPointUsers(search = '', after?: number): Promise<GamePointUsersPage> {
    const params: Record<string, string | number> = {}
    if (search.trim()) params.search = search.trim()
    if (after !== undefined) params.after = after
    const { data } = await apiClient.get<GamePointUsersPage>('/admin/games/points/users', { params })
    return data
  },
  async listPointAdjustments(userId: number): Promise<GamePointAdjustment[]> {
    const { data } = await apiClient.get<GamePointAdjustment[]>(
      `/admin/games/points/users/${userId}/adjustments`
    )
    return data
  },
  async adjustPoints(
    userId: number,
    payload: { request: string; delta: number; reason: string }
  ): Promise<{ balance: string }> {
    const { data } = await apiClient.post<{ balance: string }>(
      `/admin/games/points/users/${userId}/adjustments`,
      payload
    )
    return data
  },
  async listPrizes(): Promise<GamePrizeCatalog> {
    const { data } = await apiClient.get<GamePrizeCatalog>('/admin/games/prizes')
    return data
  },
  async savePrize(payload: GamePrizeSavePayload): Promise<{ ok: boolean; imported?: number }> {
    const { data } = await apiClient.post<{ ok: boolean; imported?: number }>(
      '/admin/games/prizes',
      payload
    )
    return data
  },
  async listOrders(before?: number): Promise<GameRewardOrdersPage> {
    const params = before !== undefined ? { before } : undefined
    const { data } = await apiClient.get<GameRewardOrdersPage>('/admin/games/orders', { params })
    return data
  },
  async fulfillOrder(id: number): Promise<{ ok: boolean }> {
    const { data } = await apiClient.post<{ ok: boolean }>('/admin/games/fulfill', { id })
    return data
  },
  async listScoreReviews(): Promise<GameScoreReview[]> {
    const { data } = await apiClient.get<GameScoreReview[]>('/admin/games/score-reviews')
    return data
  },
  async reviewScore(id: string, approve: boolean): Promise<{ approved: boolean }> {
    const { data } = await apiClient.post<{ approved: boolean }>('/admin/games/score-reviews', {
      id,
      approve
    })
    return data
  }
}

export default gamesAdminAPI
