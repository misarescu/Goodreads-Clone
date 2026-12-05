import { BookCard, Empty, ErrorNote, Loading } from './parts.jsx'
import { useFetch } from './useFetch.js'

export function SearchResults({ q, onOpen }) {
  const params = new URLSearchParams({ q, limit: 20, offset: 0 })
  const { status, data, error } = useFetch(`/api/books/search?${params}`)
  return (
    <div className="stack">
      <h1>Search results for “{q}”</h1>
      {status === 'loading' && <Loading what="results" />}
      {status === 'error' && <ErrorNote>Could not search books: {error.message}</ErrorNote>}
      {status === 'ok' && (data?.books ?? []).length === 0 && <Empty>No books found.</Empty>}
      {status === 'ok' && (data?.books ?? []).length > 0 && (
        <>
          <p className="muted">{data.total} {data.total === 1 ? 'result' : 'results'}</p>
          <ul className="grid">
            {data.books.map((b) => (
              <BookCard key={b.id} book={{ ...b, bookId: b.id, average_rating: b.average_rating ?? null }} onOpen={onOpen} />
            ))}
          </ul>
        </>
      )}
    </div>
  )
}
