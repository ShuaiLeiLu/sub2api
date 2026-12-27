import fs from 'node:fs'
import path from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
// @ts-expect-error plain ESM module served from public/games-app
import { createRewards } from '../../../../public/games-app/rewards.js'

const gamesAppHtml = fs.readFileSync(
  path.resolve(__dirname, '../../../../public/games-app/index.html'),
  'utf8'
)

describe('games-app rewards DOM integration', () => {
  const originalFetch = globalThis.fetch

  beforeEach(() => {
    document.documentElement.innerHTML = gamesAppHtml
    localStorage.clear()
    // jsdom does not implement HTMLDialogElement.showModal/close natively
    const dialog = document.querySelector('#redeem-dialog') as HTMLDialogElement & {
      open: boolean
      showModal: () => void
      close: () => void
    }
    dialog.open = false
    dialog.showModal = vi.fn(() => {
      dialog.open = true
    })
    dialog.close = vi.fn(() => {
      dialog.open = false
    })
  })

  afterEach(() => {
    globalThis.fetch = originalFetch
    vi.restoreAllMocks()
  })

  it('mounts cleanly against index.html and handles rewards tab, redeem submit, and dismiss', async () => {
    const fetchMock = vi.fn().mockImplementation((url: string) => {
      if (url === '/api/v1/games/rewards') {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              code: 0,
              data: {
                balance: 200,
                prizes: [
                  {
                    id: 7,
                    category: '兑换券',
                    name: '测试兑换券',
                    description: '测试说明',
                    cost: 50,
                    stock: 3
                  }
                ]
              }
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } }
          )
        )
      }
      if (url.startsWith('/api/v1/games/rewards/orders')) {
        return Promise.resolve(
          new Response(JSON.stringify({ code: 0, data: { orders: [], more: false } }), {
            status: 200,
            headers: { 'Content-Type': 'application/json' }
          })
        )
      }
      return Promise.resolve(new Response(JSON.stringify({ code: 0, data: {} }), { status: 200 }))
    })
    globalThis.fetch = fetchMock as typeof fetch

    const post = vi.fn().mockResolvedValue({ id: 99 })
    const toast = vi.fn()
    const $ = (selector: string) => document.querySelector(selector)

    const rewards = createRewards({
      $,
      post,
      escapeHTML: (value: string) => String(value),
      toast
    })

    // Opening rewards view must not throw and should update #reward-subtitle & list prizes
    rewards.show('rewards', { id: 1, username: 'alice' })
    await vi.waitFor(() => {
      expect(document.querySelector('#prize-list')?.textContent).toContain('测试兑换券')
    })

    const dialog = document.querySelector('#redeem-dialog') as HTMLDialogElement
    const redeemBtn = document.querySelector('button[data-prize="7"]') as HTMLButtonElement
    redeemBtn.click()
    expect(dialog.showModal).toHaveBeenCalledTimes(1)

    // Cancel button with data-dismiss closes the dialog
    const cancelBtn = dialog.querySelector('[data-dismiss]') as HTMLButtonElement
    cancelBtn.click()
    expect(dialog.close).toHaveBeenCalledTimes(1)

    // Re-open and submit form
    redeemBtn.click()
    const form = document.querySelector('#redeem-form') as HTMLFormElement
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
    await vi.waitFor(() => {
      expect(post).toHaveBeenCalledWith(
        '/api/v1/games/rewards/redeem',
        expect.objectContaining({ prize: 7, cost: 50 }),
        false,
        { optionalAuth: false }
      )
    })
    expect(toast).toHaveBeenCalledWith('兑换成功，订单 #99')
  })

  it('keeps all static DOM IDs referenced by games-app JS modules present in index.html', () => {
    const ids = new Set(Array.from(gamesAppHtml.matchAll(/\bid="([^"]+)"/g), m => m[1]))
    const dir = path.resolve(__dirname, '../../../../public/games-app')
    for (const file of fs.readdirSync(dir)) {
      if (!file.endsWith('.js')) continue
      const src = fs.readFileSync(path.join(dir, file), 'utf8')
      const missing: string[] = []
      for (const match of src.matchAll(/(?:\$|querySelector)\(\s*["']#([a-zA-Z0-9_-]+)["']\s*\)/g)) {
        if (!ids.has(match[1])) missing.push(match[1])
      }
      expect(missing, `Missing DOM IDs in ${file}`).toEqual([])
    }
  })
})
