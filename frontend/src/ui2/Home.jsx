import { Empty, ErrorNote, Loading, Ring, BookCard } from './parts.jsx'
import { ShelfBooks } from './ShelfBooks.jsx'
import { useFetch } from './useFetch.js'

export function ChallengeSummary({ userId }) {
  const year = new Date().getFullYear()
  const { status, data, error } = useFetch(`/api/users/${userId}/challenges/${year}`)
  if (status === 'loading') return <Loading what="challenge" />
  if (status === 'error' && error.status === 404) {
    return <Empty>No {year} reading challenge yet. Set a goal on the Challenge page.</Empty>
  }
  if (status === 'error') return <ErrorNote>Could not load reading challenge: {error.message}</ErrorNote>
  return (
    <div className="row">
      <Ring value={data.finished} max={data.goal} label={`${data.finished} of ${data.goal} books in ${year}`} />
      <p>{data.finished} of {data.goal} books read in {year}</p>
    </div>
  )
}

export function RecommendationCards({ userId, limit, onOpen }) {
  const { status, data, error } = useFetch(`/api/users/${userId}/recommendations`)
  if (status !== 'ok' && status !== 'error') return <Loading what="recommendations" />
  if (status === 'error') return <ErrorNote>Could not load recommendations: {error.message}</ErrorNote>
  if (!data || data.length === 0) {
    return <Empty>No recommendations yet. Finish some books to get suggestions.</Empty>
  }
  return (
    <ul className="grid">
      {data.slice(0, limit).map((b) => (
        <BookCard key={b.id} book={{ ...b, bookId: b.id }} onOpen={onOpen}>
          {b.because?.length > 0 && (
            <span className="muted small">Because readers who finished {b.because.join(', ')} also finished this</span>
          )}
        </BookCard>
      ))}
    </ul>
  )
}

export function Home({ userId, onOpen }) {
  const shelves = useFetch(`/api/users/${userId}/shelves`)
  const reading = shelves.data?.find((s) => /currently reading/i.test(s.name))
  return (
    <div className="stack">
      <h1>Home</h1>
      <section aria-labelledby="home-reading" className="panel">
        <h2 id="home-reading">Currently reading</h2>
        {shelves.status === 'loading' && <Loading what="shelves" />}
        {shelves.status === 'error' && <ErrorNote>Could not load shelves: {shelves.error.message}</ErrorNote>}
        {shelves.status === 'ok' && !reading && <Empty>You are not reading anything right now.</Empty>}
        {reading && (
          <ShelfBooks shelfId={reading.id} showProgress onOpen={onOpen} empty="You are not reading anything right now." />
        )}
      </section>
      <section aria-labelledby="home-challenge" className="panel">
        <h2 id="home-challenge">Reading challenge</h2>
        <ChallengeSummary userId={userId} />
      </section>
      <section aria-labelledby="home-recs" className="panel">
        <h2 id="home-recs">You might like</h2>
        <RecommendationCards userId={userId} limit={4} onOpen={onOpen} />
      </section>
    </div>
  )
}
