import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchShelfBooks } from './api.js'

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
