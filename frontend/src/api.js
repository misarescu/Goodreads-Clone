export async function fetchJSON(url, signal, options = {}) {
  const res = await fetch(url, { ...options, signal })
  if (!res.ok) {
    const err = new Error(`Request failed (${res.status})`)
    err.status = res.status
    throw err
  }
  if (res.status === 204) return null
  return res.json()
}

// Fetches every page of a user's shelves, following `total`, and returns them as one array.
export async function fetchUserShelves(userId, signal) {
  const limit = 100
  const shelves = []
  let total = 0
  do {
    const page = await fetchJSON(`/api/users/${userId}/shelves?limit=${limit}&offset=${shelves.length}`, signal)
    const items = page?.shelves ?? []
    total = page?.total ?? 0
    shelves.push(...items)
    if (items.length === 0) break
  } while (shelves.length < total)
  return shelves
}

export const shelvesExportUrl = (userId) =>
  `/api/users/${encodeURIComponent(userId)}/shelves/export.csv`

const SHELF_BOOKS_PAGE = 100

// Fetches every book on a shelf. The endpoint pages ({ books, total, limit, offset }),
// so follow total until all rows are in.
export async function fetchShelfBooks(shelfId, signal) {
  const rows = []
  let total = 0
  do {
    const page = await fetchJSON(
      `/api/shelves/${shelfId}/books?limit=${SHELF_BOOKS_PAGE}&offset=${rows.length}`, signal)
    const books = page.books ?? []
    rows.push(...books)
    total = page.total ?? 0
    if (books.length === 0) break
  } while (rows.length < total)
  return rows
}

// Sets a book's reading progress. Send pages_read for a book with a page count,
// progress_percent for one without. Failures carry the API's message (the
// server's {"Error": "..."} body) in err.apiMessage for 400 responses.
export async function updateShelfBookProgress(shelfId, bookId, progress, signal) {
  const res = await fetch(`/api/shelves/${shelfId}/books/${bookId}/progress`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(progress),
    signal,
  })
  if (!res.ok) {
    const err = new Error(`Request failed (${res.status})`)
    err.status = res.status
    if (res.status === 400) {
      const body = await res.json().catch(() => null)
      if (typeof body?.Error === 'string') err.apiMessage = body.Error
    }
    throw err
  }
  return res.json()
}

// Sends a JSON shelf mutation. Failures carry the API's message (the server's
// {"Error": "..."} body) in err.apiMessage for 400 and 409 responses.
async function mutateShelf(url, method, body) {
  const res = await fetch(url, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) {
    const err = new Error(`Request failed (${res.status})`)
    err.status = res.status
    if (res.status === 400 || res.status === 409) {
      const parsed = await res.json().catch(() => null)
      if (typeof parsed?.Error === 'string') err.apiMessage = parsed.Error
    }
    throw err
  }
  return res.status === 204 ? null : res.json()
}

export const createShelf = (userId, name) =>
  mutateShelf('/api/shelves', 'POST', { user_id: Number(userId), name })

export const renameShelf = (shelfId, name) =>
  mutateShelf(`/api/shelves/${shelfId}`, 'PUT', { name })

export const deleteShelf = (shelfId) => mutateShelf(`/api/shelves/${shelfId}`, 'DELETE')

// Creates a book. Failures carry the API's message (the server's {"Error": "..."}
// body) in err.apiMessage for 400 responses.
export async function createBook(book, signal) {
  const res = await fetch('/api/books', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(book),
    signal,
  })
  if (!res.ok) {
    const err = new Error(`Request failed (${res.status})`)
    err.status = res.status
    if (res.status === 400) {
      const body = await res.json().catch(() => null)
      if (typeof body?.Error === 'string') err.apiMessage = body.Error
    }
    throw err
  }
  return res.json()
}

// Lists one page of the books carrying a tag (a plain array of books).
export const fetchBooksByTag = (tag, limit, offset, signal) => {
  const params = new URLSearchParams({ tag, limit, offset })
  return fetchJSON(`/api/books?${params}`, signal)
}
