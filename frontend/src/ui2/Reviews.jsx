import { useState } from 'react'
import { fetchJSON } from '../api.js'
import { Empty, ErrorNote, Field, Loading, Stars } from './parts.jsx'
import { useFetch } from './useFetch.js'

function ReviewForm({ bookId, userId, existing, onChanged }) {
  const [rating, setRating] = useState(existing ? String(existing.rating) : '5')
  const [body, setBody] = useState(existing ? existing.body : '')
  const [busy, setBusy] = useState(false)
  const [fieldError, setFieldError] = useState('')
  const [error, setError] = useState('')

  const run = async (url, options) => {
    setBusy(true)
    setError('')
    try {
      await fetchJSON(url, undefined, options)
      onChanged()
    } catch (err) {
      setError(`Could not save review: ${err.message}`)
    } finally {
      setBusy(false)
    }
  }
  const submit = (e) => {
    e.preventDefault()
    if (body.trim() === '') {
      setFieldError('Write a few words about the book.')
      return
    }
    setFieldError('')
    run(`/api/books/${bookId}/reviews`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ user_id: Number(userId), rating: Number(rating), body }),
    })
  }
  return (
    <form className="stack panel" onSubmit={submit} noValidate>
      <h3>{existing ? 'Your review' : 'Write a review'}</h3>
      <Field label="Rating">
        <select value={rating} onChange={(e) => setRating(e.target.value)}>
          {[1, 2, 3, 4, 5].map((n) => <option key={n} value={n}>{n} {n === 1 ? 'star' : 'stars'}</option>)}
        </select>
      </Field>
      <Field label="Review" error={fieldError}>
        <textarea rows={4} maxLength={5000} value={body} onChange={(e) => setBody(e.target.value)} />
      </Field>
      <div className="row">
        <button type="submit" disabled={busy}>{busy ? 'Saving…' : 'Save review'}</button>
        {existing && (
          <button type="button" className="secondary" disabled={busy}
            onClick={() => run(`/api/books/${bookId}/reviews/${userId}`, { method: 'DELETE' })}>
            Delete my review
          </button>
        )}
      </div>
      {error && <ErrorNote>{error}</ErrorNote>}
    </form>
  )
}

// A book's reviews (newest first) and the selected user's review form.
export function ReviewsSection({ bookId, userId, onChanged }) {
  const { status, data, error, reload } = useFetch(`/api/books/${bookId}/reviews?limit=50&offset=0&sort=recent`)
  if (status !== 'ok' && status !== 'error') return <Loading what="reviews" />
  if (status === 'error') return <ErrorNote>Could not load reviews: {error.message}</ErrorNote>
  const reviews = data ?? []
  const mine = reviews.find((r) => String(r.user_id) === String(userId))
  return (
    <div className="stack">
      {reviews.length === 0 ? (
        <Empty>No reviews yet. Be the first to write one.</Empty>
      ) : (
        <ul className="reviews">
          {reviews.map((r) => (
            <li key={r.id} className="panel">
              <strong>{r.username}</strong> <Stars value={r.rating} />
              <p>{r.body}</p>
            </li>
          ))}
        </ul>
      )}
      <ReviewForm key={`${bookId}:${userId}:${mine ? mine.id : ''}`}
        bookId={bookId} userId={userId} existing={mine}
        onChanged={() => { reload(); onChanged?.() }} />
    </div>
  )
}

export function ReviewsPage({ userId }) {
  const books = useFetch('/api/books?limit=100')
  const [pick, setPick] = useState('')
  if (books.status !== 'ok' && books.status !== 'error') return <Loading what="books" />
  if (books.status === 'error') return <ErrorNote>Could not load books: {books.error.message}</ErrorNote>
  const list = books.data ?? []
  const bookId = pick || (list[0] ? String(list[0].id) : '')
  return (
    <div className="stack">
      <h1>Reviews</h1>
      {list.length === 0 ? (
        <Empty>No books yet. Add a book to review it.</Empty>
      ) : (
        <>
          <Field label="Book">
            <select value={bookId} onChange={(e) => setPick(e.target.value)}>
              {list.map((b) => <option key={b.id} value={b.id}>{b.title}</option>)}
            </select>
          </Field>
          <ReviewsSection bookId={bookId} userId={userId} />
        </>
      )}
    </div>
  )
}
