import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fetchJSON, fetchMe, fetchShelfBooks, login, onUnauthorized } from './api.js'

const page = (body) => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(body) })

describe('fetchShelfBooks', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('follows total across pages', async () => {
    const fetch = vi.fn((url) => {
      const offset = Number(new URL(url, 'http://x').searchParams.get('offset'))
      const books = offset === 0 ? [{ id: 1 }, { id: 2 }] : [{ id: 3 }]
      return page({ books, total: 3, limit: 2, offset })
    })
    vi.stubGlobal('fetch', fetch)
    const rows = await fetchShelfBooks(5)
    expect(rows.map((r) => r.id)).toEqual([1, 2, 3])
    expect(fetch.mock.calls.map((c) => c[0])).toEqual([
      '/api/shelves/5/books?limit=100&offset=0',
      '/api/shelves/5/books?limit=100&offset=2',
    ])
  })

  it('stops on an empty page even if total is larger', async () => {
    vi.stubGlobal('fetch', vi.fn(() => page({ books: [], total: 4, limit: 100, offset: 0 })))
    expect(await fetchShelfBooks(5)).toEqual([])
  })
})

describe('auth', () => {
  beforeEach(() => localStorage.clear())

  it('sends the stored token as a bearer header on fetchJSON', async () => {
    localStorage.setItem('gr_token', 't1')
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({}) })))
    await fetchJSON('/api/x')
    expect(fetch.mock.calls[0][1].headers.Authorization).toBe('Bearer t1')
    vi.unstubAllGlobals()
  })

  it('login stores the token; a 401 elsewhere clears it and notifies', async () => {
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({
      ok: true, status: 200, json: () => Promise.resolve({ token: 'abc', user: { id: 1 } }),
    })))
    expect(await login('a', 'b')).toEqual({ id: 1 })
    expect(localStorage.getItem('gr_token')).toBe('abc')
    const spy = vi.fn()
    const off = onUnauthorized(spy)
    fetch.mockImplementation(() => Promise.resolve({ ok: false, status: 401 }))
    await expect(fetchMe()).rejects.toMatchObject({ status: 401 })
    expect(localStorage.getItem('gr_token')).toBeNull()
    expect(spy).toHaveBeenCalledTimes(1)
    off()
    vi.unstubAllGlobals()
  })

  it('a failed login does not trigger the 401 handling', async () => {
    const spy = vi.fn()
    const off = onUnauthorized(spy)
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({
      ok: false, status: 401, json: () => Promise.resolve({ Error: 'invalid credentials' }),
    })))
    await expect(login('a', 'b')).rejects.toMatchObject({ status: 401, apiMessage: 'invalid credentials' })
    expect(spy).not.toHaveBeenCalled()
    off()
    vi.unstubAllGlobals()
  })
})
