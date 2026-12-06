import { useState } from 'react'
import { fetchJSON, fetchShelfBooks, updateShelfBookProgress } from '../api.js'
import { BookCard, Empty, ErrorNote, Field, Loading, ProgressBar } from './parts.jsx'
import { useFetch } from './useFetch.js'

// useFetch fetcher: the url names the shelf, so cache keys stay per shelf.
const listShelf = (url, signal) => fetchShelfBooks(url.split('/')[3], signal)

function ProgressControls({ shelfId, row, onSaved }) {
  const pages = row.page_count?.Valid ? row.page_count.Int64 : 0
  const [value, setValue] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const label = pages ? 'Pages read' : 'Percent read'
  const max = pages || 100

  const save = async (progress) => {
    setBusy(true)
    setError('')
    try {
      onSaved(await updateShelfBookProgress(shelfId, row.book_id, progress))
      setValue('')
    } catch (err) {
      setError(err.apiMessage ?? 'Could not save progress. Please try again.')
    } finally {
      setBusy(false)
    }
  }
  const submit = (e) => {
    e.preventDefault()
    const n = Number(value)
    if (value.trim() === '' || !Number.isInteger(n) || n < 0 || n > max) {
      setError(`${label} must be a whole number from 0 to ${max}.`)
      return
    }
    save({ [pages ? 'pages_read' : 'progress_percent']: n })
  }
  return (
    <form className="inline-form" onSubmit={submit} noValidate>
      <Field label={label} error={error}>
        <input type="number" min="0" max={max} value={value} disabled={busy} onChange={(e) => setValue(e.target.value)} />
      </Field>
      <div className="row">
        <button type="submit" disabled={busy}>Save progress</button>
        <button type="button" className="secondary" disabled={busy}
          onClick={() => save(pages ? { pages_read: pages } : { progress_percent: 100 })}>
          Mark as finished
        </button>
      </div>
    </form>
  )
}

function MoveControl({ shelfId, row, shelves, onMoved }) {
  const [error, setError] = useState('')
  const others = shelves.filter((s) => s.id !== shelfId)
  if (others.length === 0) return null
  const move = async (to) => {
    if (!to) return
    setError('')
    try {
      await fetchJSON(`/api/shelves/${shelfId}/books/${row.book_id}/move`, undefined, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ to_shelf_id: Number(to) }),
      })
      onMoved(row.id)
    } catch (err) {
      setError(err.status === 409 ? 'That book is already on this shelf.' : 'Could not move the book.')
    }
  }
  return (
    <Field label="Move to shelf" error={error}>
      <select value="" onChange={(e) => move(e.target.value)}>
        <option value="">Choose a shelf…</option>
        {others.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
      </select>
    </Field>
  )
}

function ShelfCard({ shelfId, row, shelves, editable, showProgress, onOpen, onChange, onMoved }) {
  // The shelf rows carry no cover or rating: take them from the book.
  const detail = useFetch(`/api/books/${row.book_id}`)
  const book = {
    bookId: row.book_id,
    title: row.title,
    author: row.author,
    cover_url: detail.data?.cover_url,
    average_rating: detail.data ? detail.data.average_rating ?? null : undefined,
  }
  const reading = row.progress_percent > 0 && !row.finished_at
  return (
    <BookCard book={book} onOpen={onOpen}>
      {(reading || editable || showProgress) && (
        <>
          <ProgressBar percent={row.progress_percent} label={`Progress of ${row.title}`} />
          <span className="muted">{row.progress_percent}% read</span>
        </>
      )}
      {editable && (
        <>
          <ProgressControls shelfId={shelfId} row={row} onSaved={(u) => onChange(row.id, u)} />
          <MoveControl shelfId={shelfId} row={row} shelves={shelves} onMoved={onMoved} />
        </>
      )}
    </BookCard>
  )
}

// The books of one shelf as a grid of cover cards. With editable, each card can
// update its progress and move to another shelf.
export function ShelfBooks({ shelfId, shelves = [], editable = false, showProgress = false, limit, onOpen, empty }) {
  const { status, data, error } = useFetch(`/api/shelves/${shelfId}/books`, listShelf)
  const [patches, setPatches] = useState({})
  const [gone, setGone] = useState([])

  if (status !== 'ok' && status !== 'error') return <Loading what="books" />
  if (status === 'error') return <ErrorNote>Could not load shelf books: {error.message}</ErrorNote>
  const rows = (data ?? []).filter((r) => !gone.includes(r.id)).map((r) => ({ ...r, ...patches[r.id] }))
  if (rows.length === 0) return <Empty>{empty ?? 'This shelf has no books yet.'}</Empty>
  return (
    <ul className="grid">
      {rows.slice(0, limit).map((r) => (
        <ShelfCard
          key={r.id} shelfId={shelfId} row={r} shelves={shelves} editable={editable} showProgress={showProgress} onOpen={onOpen}
          onChange={(id, u) => {
            setPatches((p) => ({ ...p, [id]: {
              pages_read: u.pages_read, progress_percent: u.progress_percent, finished_at: u.finished_at,
            } }))
          }}
          onMoved={(id) => setGone((g) => [...g, id])}
        />
      ))}
    </ul>
  )
}
