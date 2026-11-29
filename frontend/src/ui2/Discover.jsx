import { useEffect, useState } from 'react'
import { fetchBooksByTag } from '../api.js'
import { BookCard, Chip, Empty, ErrorNote, Loading } from './parts.jsx'
import { RecommendationCards } from './Home.jsx'
import { useFetch } from './useFetch.js'

const PAGE = 20

export function TagBooks({ tag, onOpen, onBack }) {
  const [state, setState] = useState({ books: [], status: 'loading', more: false })
  const [offset, setOffset] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    fetchBooksByTag(tag, PAGE, offset, controller.signal)
      .then((page) => {
        const list = Array.isArray(page) ? page : []
        setState((s) => ({ books: offset === 0 ? list : [...s.books, ...list], status: 'ok', more: list.length === PAGE }))
      })
      .catch((err) => {
        if (err.name !== 'AbortError') setState((s) => ({ ...s, status: 'error', message: err.message }))
      })
    return () => controller.abort()
  }, [tag, offset])
  return (
    <div className="stack">
      <button type="button" className="secondary back" onClick={onBack}>← Back</button>
      <h1>Books tagged “{tag}”</h1>
      {state.books.length > 0 && (
        <ul className="grid">
          {state.books.map((b) => (
            <BookCard key={b.id} book={{ ...b, bookId: b.id, average_rating: b.average_rating ?? null }} onOpen={onOpen} />
          ))}
        </ul>
      )}
      {state.status === 'loading' && <Loading what="books" />}
      {state.status === 'error' && <ErrorNote>Could not load books: {state.message}</ErrorNote>}
      {state.status === 'ok' && state.books.length === 0 && <Empty>No books with this tag.</Empty>}
      {state.status === 'ok' && state.more && (
        <button type="button" onClick={() => { setState((s) => ({ ...s, status: 'loading' })); setOffset(state.books.length) }}>
          Load more
        </button>
      )}
    </div>
  )
}

export function Discover({ userId, onOpen, onTag }) {
  const tags = useFetch('/api/tags?limit=50&offset=0')
  return (
    <div className="stack">
      <h1>Discover</h1>
      <section aria-labelledby="disc-recs" className="stack">
        <h2 id="disc-recs">Recommended for you</h2>
        <RecommendationCards userId={userId} onOpen={onOpen} />
      </section>
      <section aria-labelledby="disc-tags" className="stack">
        <h2 id="disc-tags">Browse by tag</h2>
        {tags.status === 'loading' && <Loading what="tags" />}
        {tags.status === 'error' && <ErrorNote>Could not load tags: {tags.error.message}</ErrorNote>}
        {tags.status === 'ok' && (tags.data?.tags ?? []).length === 0 && <Empty>No tags yet.</Empty>}
        {tags.status === 'ok' && (
          <div className="chips">
            {(tags.data?.tags ?? []).map((t) => (
              <Chip key={t.tag} onClick={() => onTag(t.tag)}>{t.tag} <span className="muted">({t.books})</span></Chip>
            ))}
          </div>
        )}
      </section>
    </div>
  )
}

