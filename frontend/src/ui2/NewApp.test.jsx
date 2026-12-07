import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import App from '../App.jsx'

const json = (body, status = 200) =>
  Promise.resolve({ ok: status < 400, status, json: () => Promise.resolve(body) })
const year = new Date().getFullYear()

const book = {
  id: 7, title: 'Dune', author: 'Frank Herbert', cover_url: null,
  page_count: { Int64: 400, Valid: true }, language: { String: 'en', Valid: true },
  isbn: { Valid: false }, release_date: { Valid: false },
  tags: ['scifi'], average_rating: 4.5, review_count: 2,
}
const shelves = [
  { id: 1, name: 'Currently Reading', is_default: true },
  { id: 2, name: 'Read', is_default: true },
]

function route(overrides = {}) {
  fetch.mockImplementation((url, opts) => {
    const key = `${opts?.method ?? 'GET'} ${url}`
    for (const [pattern, fn] of Object.entries(overrides)) {
      if (key.startsWith(pattern)) return fn(url, opts)
    }
    if (url === '/api/users') return json([{ id: 1, username: 'alice', email: 'a@x.io' }])
    if (url.startsWith('/api/users/1/shelves?')) return json({ shelves, total: shelves.length, limit: 100, offset: 0 })
    if (url.startsWith('/api/shelves/1/books?')) {
      return json({ books: [{ id: 11, book_id: 7, title: 'Dune', author: 'Frank Herbert', progress_percent: 40,
        pages_read: 160, page_count: { Int64: 400, Valid: true }, finished_at: null }], total: 1, limit: 100, offset: 0 })
    }
    if (url.startsWith('/api/shelves/2/books?')) return json({ books: [], total: 0, limit: 100, offset: 0 })
    if (url === '/api/books/7') return json(book)
    if (url === '/api/books/7/ratings') return json({ stars: { 1: 0, 2: 0, 3: 0, 4: 1, 5: 1 } })
    if (url.startsWith('/api/books/7/similar')) {
      return json({ books: [{ book: { ...book, id: 8, title: 'Emperor' }, sharedTags: ['scifi'] }] })
    }
    if (url.startsWith('/api/books/7/reviews?')) {
      return json([{ id: 1, user_id: 2, username: 'bob', rating: 5, body: 'Great' }])
    }
    if (url.startsWith('/api/books?limit=100')) return json([book])
    if (url === `/api/users/1/challenges/${year}`) {
      return json({ goal: 10, finished: 3, ahead_by: 1, books: [] })
    }
    if (url === '/api/users/1/recommendations') {
      return json([{ id: 9, title: 'Hyperion', author: 'Dan Simmons', because: ['Dune'] }])
    }
    if (url.startsWith('/api/tags')) return json({ tags: [{ tag: 'scifi', books: 2 }] })
    if (url.startsWith('/api/books?tag=')) return json([{ ...book, id: 7 }])
    if (url.startsWith('/api/books/search')) return json({ books: [book], total: 1 })
    return new Promise(() => {})
  })
}

const renderNew = () => render(<App />)
const goTo = async (name) => {
  await screen.findByRole('navigation', { name: 'Main' })
  fireEvent.click(within(screen.getByRole('navigation', { name: 'Main' })).getByRole('button', { name }))
}

beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn())
  route()
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('app shell', () => {
  it('renders the shell with data-ui v2 and reaches every page', async () => {
    const { container } = renderNew()
    expect(container.querySelector('[data-ui="v2"]')).toBeTruthy()
    expect(await screen.findByText('Goodreads')).toBeTruthy()
    expect(screen.getByLabelText('Search books')).toBeTruthy()
    expect((await screen.findByLabelText('User')).value).toBe('1')
    const names = within(screen.getByRole('navigation', { name: 'Main' }))
      .getAllByRole('button').map((b) => b.textContent)
    expect(names).toEqual(['Home', 'My shelves', 'Reviews', 'Challenge', 'Discover', 'Add a book'])
  })
})

describe('new UI pages', () => {
  it('Home shows reading progress, the challenge and recommendations', async () => {
    renderNew()
    expect(await screen.findByRole('progressbar', { name: 'Progress of Dune' })).toBeTruthy()
    expect(await screen.findByRole('img', { name: `3 of 10 books in ${year}` })).toBeTruthy()
    expect(await screen.findByText('Hyperion')).toBeTruthy()
  })

  it('Home shows empty states', async () => {
    route({
      'GET /api/users/1/shelves': () => json({ shelves: [], total: 0, limit: 100, offset: 0 }),
      [`GET /api/users/1/challenges/${year}`]: () => json({}, 404),
      'GET /api/users/1/recommendations': () => json([]),
    })
    renderNew()
    expect(await screen.findByText('You are not reading anything right now.')).toBeTruthy()
    expect(await screen.findByText(/No \d+ reading challenge yet/)).toBeTruthy()
    expect(await screen.findByText(/No recommendations yet/)).toBeTruthy()
  })

  it('Shelves shows tabs and cover cards, saves progress and moves a book', async () => {
    renderNew()
    await goTo('My shelves')
    expect(await screen.findByRole('tab', { name: 'Currently Reading' })).toBeTruthy()
    expect(await screen.findByText('Dune')).toBeTruthy()
    await screen.findByRole('img', { name: '4.5 out of 5 stars' })
    route({
      'PUT /api/shelves/1/books/7/progress': () =>
        json({ pages_read: 200, progress_percent: 50, finished_at: null }),
      'POST /api/shelves/1/books/7/move': () => json({}),
    })
    fireEvent.change(screen.getByLabelText('Pages read'), { target: { value: '200' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save progress' }))
    expect(await screen.findByText('50% read')).toBeTruthy()
    fireEvent.change(screen.getByLabelText('Move to shelf'), { target: { value: '2' } })
    expect(await screen.findByText('This shelf has no books yet.')).toBeTruthy()
    const move = fetch.mock.calls.find((c) => c[0] === '/api/shelves/1/books/7/move')
    expect(JSON.parse(move[1].body)).toEqual({ to_shelf_id: 2 })
  })

  it('Shelves validates progress', async () => {
    renderNew()
    await goTo('My shelves')
    await screen.findByText('Dune')
    fireEvent.change(screen.getByLabelText('Pages read'), { target: { value: '999' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save progress' }))
    expect(await screen.findByText('Pages read must be a whole number from 0 to 400.')).toBeTruthy()
  })

  it('Book detail shows metadata, tag chips, spread, reviews and similar books', async () => {
    renderNew()
    await goTo('My shelves')
    fireEvent.click(await screen.findByRole('button', { name: 'Dune' }))
    expect(await screen.findByRole('heading', { name: 'Dune' })).toBeTruthy()
    expect(await screen.findByText('400 pages · en')).toBeTruthy()
    expect(await screen.findByRole('group', { name: 'Rating spread' })).toBeTruthy()
    expect(await screen.findByText('Great')).toBeTruthy()
    expect(await screen.findByText('Emperor')).toBeTruthy()
    fireEvent.click(within(screen.getByLabelText('Tags')).getByRole('button', { name: 'scifi' }))
    expect(await screen.findByRole('heading', { name: 'Books tagged “scifi”' })).toBeTruthy()
  })

  it('Reviews validates and saves a review', async () => {
    renderNew()
    await goTo('Reviews')
    expect(await screen.findByText('Great')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Save review' }))
    expect(await screen.findByText('Write a few words about the book.')).toBeTruthy()
    route({ 'POST /api/books/7/reviews': () => json({}, 201) })
    fireEvent.change(screen.getByLabelText('Review'), { target: { value: 'Loved it' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save review' }))
    await waitFor(() =>
      expect(fetch.mock.calls.some((c) => c[1]?.method === 'POST' && c[0] === '/api/books/7/reviews')).toBe(true))
  })

  describe('Book detail after a review changes', () => {
    const mine = { id: 5, user_id: 1, username: 'alice', rating: 5, body: 'Loved it' }
    const stateful = (hasReview) => {
      const state = { reviewed: hasReview }
      route({
        'GET /api/books/7/reviews?': () => json(state.reviewed ? [mine] : []),
        'GET /api/books/7/ratings': () => json({ stars: { 1: 0, 2: 0, 3: 0, 4: 0, 5: state.reviewed ? 1 : 0 } }),
        'POST /api/books/7/reviews': () => { state.reviewed = true; return json({}, 201) },
        'DELETE /api/books/7/reviews/1': () => { state.reviewed = false; return json({}, 200) },
        'GET /api/books/7': () => json({
          ...book, review_count: state.reviewed ? 1 : 0, average_rating: state.reviewed ? 5 : null,
        }),
      })
    }
    const openBook = async () => {
      renderNew()
      await goTo('My shelves')
      fireEvent.click(await screen.findByRole('button', { name: 'Dune' }))
      await screen.findByRole('heading', { name: 'Dune' })
    }

    it('updates the count and rating spread after saving a review', async () => {
      stateful(false)
      await openBook()
      expect(await screen.findByText('0 reviews')).toBeTruthy()
      fireEvent.change(await screen.findByLabelText('Review'), { target: { value: 'Loved it' } })
      fireEvent.click(screen.getByRole('button', { name: 'Save review' }))
      expect(await screen.findByText('Your review')).toBeTruthy()
      expect(await screen.findByText('1 review')).toBeTruthy()
      expect(await screen.findByRole('img', { name: '1 review with 5 stars' })).toBeTruthy()
    })

    it('updates the count and rating spread after deleting a review', async () => {
      stateful(true)
      await openBook()
      expect(await screen.findByText('1 review')).toBeTruthy()
      fireEvent.click(await screen.findByRole('button', { name: 'Delete my review' }))
      expect(await screen.findByText('Write a review')).toBeTruthy()
      expect(await screen.findByText('0 reviews')).toBeTruthy()
      expect(await screen.findByRole('img', { name: '0 reviews with 5 stars' })).toBeTruthy()
    })
  })

  it('Challenge shows the ring and the goal form when unset', async () => {
    renderNew()
    await goTo('Challenge')
    expect(await screen.findByText('3 of 10 books')).toBeTruthy()
    expect(screen.getByText('1 book ahead of schedule')).toBeTruthy()
    cleanup()
    route({ [`GET /api/users/1/challenges/${year}`]: () => json({}, 404) })
    renderNew()
    await goTo('Challenge')
    fireEvent.click(await screen.findByRole('button', { name: 'Set goal' }))
    expect(await screen.findByText('The goal must be a whole number from 1 to 1000.')).toBeTruthy()
  })

  it('Discover shows recommendations and tags that open their books', async () => {
    renderNew()
    await goTo('Discover')
    expect(await screen.findByText('Hyperion')).toBeTruthy()
    fireEvent.click(await screen.findByRole('button', { name: /scifi/ }))
    expect(await screen.findByRole('heading', { name: 'Books tagged “scifi”' })).toBeTruthy()
    expect(await screen.findByText('Dune')).toBeTruthy()
  })

  it('Add a book validates the form and creates the book', async () => {
    renderNew()
    await goTo('Add a book')
    fireEvent.click(screen.getByRole('button', { name: 'Add book' }))
    expect(await screen.findByText('Title is required.')).toBeTruthy()
    expect(screen.getByText('Author is required.')).toBeTruthy()
    route({ 'POST /api/books': () => json({ title: 'Emma' }, 201) })
    fireEvent.change(screen.getByLabelText('Title'), { target: { value: 'Emma' } })
    fireEvent.change(screen.getByLabelText('Author'), { target: { value: 'Austen' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add book' }))
    expect(await screen.findByText('Added Emma')).toBeTruthy()
  })

  it('Search results open from the top bar box', async () => {
    renderNew()
    fireEvent.change(await screen.findByLabelText('Search books'), { target: { value: 'dune' } })
    expect(await screen.findByRole('heading', { name: 'Search results for “dune”' })).toBeTruthy()
    expect(await screen.findByText('1 result')).toBeTruthy()
  })
})

describe('fetchUserShelves', () => {
  it('follows total across pages', async () => {
    const { fetchUserShelves } = await import('../api.js')
    const all = Array.from({ length: 130 }, (_, i) => ({ id: i + 1, name: `S${i}` }))
    fetch.mockImplementation((url) => {
      const q = new URL(url, 'http://x').searchParams
      const offset = Number(q.get('offset'))
      const limit = Number(q.get('limit'))
      return json({ shelves: all.slice(offset, offset + limit), total: all.length, limit, offset })
    })
    const got = await fetchUserShelves(1)
    expect(got).toHaveLength(130)
    expect(fetch).toHaveBeenCalledTimes(2)
  })
})
