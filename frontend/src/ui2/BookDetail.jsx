import { useState } from 'react'
import { fetchJSON } from '../api.js'
import { BookCard, Chip, CoverImage, ErrorNote, Loading, Stars } from './parts.jsx'
import { ReviewsSection } from './Reviews.jsx'
import { useFetch } from './useFetch.js'

// Returns the latest loaded data for a book, keeping it while a refresh is in flight.
function useLastOk(bookId, res) {
  const [last, setLast] = useState({ bookId, data: undefined })
  if (res.status === 'ok' && (last.bookId !== bookId || last.data !== res.data)) {
    setLast({ bookId, data: res.data })
    return res.data
  }
  return last.bookId === bookId ? last.data : undefined
}

function RatingSpread({ bookId, version }) {
  const data = useLastOk(bookId, useFetch(`/api/books/${bookId}/ratings`, fetchJSON, version))
  if (!data) return null
  const counts = [5, 4, 3, 2, 1].map((n) => [n, data.stars?.[String(n)] ?? 0])
  const max = Math.max(1, ...counts.map(([, c]) => c))
  return (
    <div className="spread" role="group" aria-label="Rating spread">
      {counts.map(([n, c]) => (
        <div key={n} className="spread-row">
          <span>{n} ★</span>
          <div className="bar" role="img" aria-label={`${c} ${c === 1 ? 'review' : 'reviews'} with ${n} stars`}>
            <div className="bar-fill" style={{ width: `${(c / max) * 100}%` }} />
          </div>
          <span className="muted">{c}</span>
        </div>
      ))}
    </div>
  )
}

function Similar({ bookId, onOpen }) {
  const { status, data } = useFetch(`/api/books/${bookId}/similar?limit=6&offset=0`)
  if (status !== 'ok' || !data?.books?.length) return null
  return (
    <section aria-labelledby="similar-h" className="stack">
      <h2 id="similar-h">Similar books</h2>
      <ul className="grid">
        {data.books.map((s) => (
          <BookCard key={s.book.id} book={{ ...s.book, bookId: s.book.id }} onOpen={onOpen} />
        ))}
      </ul>
    </section>
  )
}

export function BookDetail({ bookId, userId, onBack, onOpen, onTag }) {
  // Bumped when a review is saved or deleted so the summary and spread reload.
  const [version, setVersion] = useState(0)
  const res = useFetch(`/api/books/${bookId}`, fetchJSON, version)
  const { status, error } = res
  const book = useLastOk(bookId, res)
  if (!book && status !== 'error') return <Loading what="book" />
  if (!book) return <ErrorNote>Could not load book: {error.message}</ErrorNote>
  const meta = [
    book.page_count?.Valid && `${book.page_count.Int64} pages`,
    book.language?.Valid && book.language.String,
    book.isbn?.Valid && `ISBN ${book.isbn.String}`,
    book.release_date?.Valid && `Released ${new Date(book.release_date.Time).getUTCFullYear()}`,
  ].filter(Boolean)
  return (
    <article className="stack">
      <button type="button" className="secondary back" onClick={onBack}>← Back</button>
      <div className="detail">
        <CoverImage title={book.title} url={book.cover_url} />
        <div className="stack">
          <h1>{book.title}</h1>
          <p>by {book.author}</p>
          <Stars value={book.average_rating ?? null} />
          <span className="muted">{book.review_count} {book.review_count === 1 ? 'review' : 'reviews'}</span>
          {meta.length > 0 && <p className="muted">{meta.join(' · ')}</p>}
          {book.tags?.length > 0 && (
            <div className="chips" aria-label="Tags">
              {book.tags.map((t) => <Chip key={t} onClick={() => onTag(t)}>{t}</Chip>)}
            </div>
          )}
        </div>
      </div>
      <RatingSpread bookId={bookId} version={version} />
      <section aria-labelledby="reviews-h" className="stack">
        <h2 id="reviews-h">Reviews</h2>
        <ReviewsSection bookId={bookId} userId={userId} onChanged={() => setVersion((v) => v + 1)} />
      </section>
      <Similar bookId={bookId} onOpen={onOpen} />
    </article>
  )
}
