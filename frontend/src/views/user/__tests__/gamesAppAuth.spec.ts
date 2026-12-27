import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
// @ts-expect-error plain ESM module served from public/games-app
import { gameFetch, isJwtAuthFailure } from '../../../../public/games-app/auth.js'

describe('games-app auth helper', () => {
  const originalFetch = globalThis.fetch

  beforeEach(() => {
    localStorage.clear()
    vi.restoreAllMocks()
  })

  afterEach(() => {
    globalThis.fetch = originalFetch
  })

  it('distinguishes Sub2API JWT 401 from game-engine player-token 401', () => {
    expect(isJwtAuthFailure(401, { code: 'TOKEN_EXPIRED', message: 'Token has expired' })).toBe(true)
    expect(isJwtAuthFailure(401, { code: 'SESSION_BINDING_MISMATCH' })).toBe(true)
    expect(isJwtAuthFailure(401, { error: '连接已过期，请刷新后重试。' })).toBe(false)
    expect(isJwtAuthFailure(500, { code: 'TOKEN_EXPIRED' })).toBe(false)
  })

  it('refreshes expired JWT on 401 and retries with the new token', async () => {
    localStorage.setItem('auth_token', 'expired-jwt')
    localStorage.setItem('refresh_token', 'valid-refresh')

    const fetchMock = vi
      .fn()
      // First call to /api/v1/games/session fails with JWT 401
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ code: 'TOKEN_EXPIRED', message: 'Token has expired' }), {
          status: 401,
          headers: { 'Content-Type': 'application/json' }
        })
      )
      // Direct /api/v1/auth/refresh succeeds
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            code: 0,
            data: {
              access_token: 'fresh-jwt',
              refresh_token: 'next-refresh',
              expires_in: 3600
            }
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } }
        )
      )
      // Retry /api/v1/games/session succeeds
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ token: 'player-123' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        })
      )

    globalThis.fetch = fetchMock as typeof fetch

    const { response, body } = await gameFetch('/api/v1/games/session', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token: null }),
      optionalAuth: true
    })

    expect(response.status).toBe(200)
    expect(body).toEqual({ token: 'player-123' })
    expect(localStorage.getItem('auth_token')).toBe('fresh-jwt')
    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect((fetchMock.mock.calls[2][1] as RequestInit).headers).toMatchObject({
      Authorization: 'Bearer fresh-jwt'
    })
  })

  it('falls back to guest mode on optional-auth endpoint when refresh fails with 401', async () => {
    localStorage.setItem('auth_token', 'dead-jwt')
    localStorage.setItem('refresh_token', 'dead-refresh')

    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ code: 'INVALID_TOKEN', message: 'Invalid token' }), {
          status: 401,
          headers: { 'Content-Type': 'application/json' }
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ code: 'INVALID_REFRESH', message: 'Expired' }), {
          status: 401,
          headers: { 'Content-Type': 'application/json' }
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ token: 'guest-tok' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        })
      )

    globalThis.fetch = fetchMock as typeof fetch

    const { response, body } = await gameFetch('/api/v1/games/session', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token: null }),
      optionalAuth: true
    })

    expect(response.status).toBe(200)
    expect(body).toEqual({ token: 'guest-tok' })
    expect(localStorage.getItem('auth_token')).toBeNull()
    expect(
      ((fetchMock.mock.calls[2][1] as RequestInit).headers as Record<string, string>).Authorization
    ).toBeUndefined()
  })

  it('does not touch Sub2API JWT when game engine returns player-token 401', async () => {
    localStorage.setItem('auth_token', 'valid-jwt')
    localStorage.setItem('refresh_token', 'valid-refresh')

    const fetchMock = vi.fn().mockResolvedValueOnce(
      new Response(JSON.stringify({ error: '连接已过期，请刷新后重试。' }), {
        status: 401,
        headers: { 'Content-Type': 'application/json' }
      })
    )

    globalThis.fetch = fetchMock as typeof fetch

    const { response } = await gameFetch('/api/v1/games/action', {
      method: 'POST',
      body: JSON.stringify({ action: 'move' }),
      optionalAuth: true
    })

    expect(response.status).toBe(401)
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(localStorage.getItem('auth_token')).toBe('valid-jwt')
  })
})
