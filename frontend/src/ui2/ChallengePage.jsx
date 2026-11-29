import { useState } from 'react'
import { fetchJSON } from '../api.js'
import { Empty, ErrorNote, Field, Loading, Ring } from './parts.jsx'
import { useFetch } from './useFetch.js'

function GoalForm({ userId, year, onSaved }) {
  const [goal, setGoal] = useState('')
  const [fieldError, setFieldError] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const submit = async (e) => {
    e.preventDefault()
    const n = Number(goal)
    if (!Number.isInteger(n) || n < 1 || n > 1000) {
      setFieldError('The goal must be a whole number from 1 to 1000.')
      return
    }
    setFieldError('')
    setBusy(true)
    try {
      await fetchJSON(`/api/users/${userId}/challenges/${year}`, undefined, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ goal: n }),
      })
      onSaved()
    } catch (err) {
      setError(`Could not save reading challenge: ${err.message}`)
      setBusy(false)
    }
  }
  return (
    <form className="inline-form" onSubmit={submit} noValidate>
      <Field label={`Books to read in ${year}`} error={fieldError}>
        <input type="number" min="1" max="1000" value={goal} onChange={(e) => setGoal(e.target.value)} />
      </Field>
      <button type="submit" disabled={busy}>{busy ? 'Saving…' : 'Set goal'}</button>
      {error && <ErrorNote>{error}</ErrorNote>}
    </form>
  )
}

function schedule(n) {
  const books = (k) => `${k} ${k === 1 ? 'book' : 'books'}`
  if (n > 0) return `${books(n)} ahead of schedule`
  if (n < 0) return `${books(-n)} behind schedule`
  return 'On schedule'
}

export function ChallengePage({ userId }) {
  const year = new Date().getFullYear()
  const { status, data, error, reload } = useFetch(`/api/users/${userId}/challenges/${year}`)
  if (status === 'loading') return <Loading what="challenge" />
  const none = status === 'error' && error.status === 404
  if (status === 'error' && !none) return <ErrorNote>Could not load reading challenge: {error.message}</ErrorNote>
  return (
    <div className="stack">
      <h1>{year} reading challenge</h1>
      {none ? (
        <>
          <Empty>You have not set a goal for {year} yet.</Empty>
          <GoalForm userId={userId} year={year} onSaved={reload} />
        </>
      ) : (
        <>
          <div className="row panel">
            <Ring value={data.finished} max={data.goal} label={`${data.finished} of ${data.goal} books in ${year}`} />
            <div>
              <p>{data.finished} of {data.goal} books</p>
              <p className="muted">{schedule(data.ahead_by)}</p>
            </div>
          </div>
          <h2>Finished this year</h2>
          {(data.books ?? []).length === 0 ? (
            <Empty>No books finished yet this year.</Empty>
          ) : (
            <ul className="plain">
              {data.books.map((b) => (
                <li key={b.id}>
                  {b.title} by {b.author}{' '}
                  <time className="muted" dateTime={b.finished_at}>
                    {new Date(b.finished_at).toLocaleDateString(undefined, { timeZone: 'UTC' })}
                  </time>
                </li>
              ))}
            </ul>
          )}
        </>
      )}
    </div>
  )
}
