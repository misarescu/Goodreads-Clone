import { useState } from 'react'
import { createShelf, shelvesExportUrl } from '../api.js'
import { Empty, ErrorNote, Field, Loading } from './parts.jsx'
import { ShelfBooks } from './ShelfBooks.jsx'
import { useFetch } from './useFetch.js'

function NewShelf({ userId, onCreated }) {
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  const submit = async (e) => {
    e.preventDefault()
    if (name.trim() === '') {
      setError('Give the shelf a name.')
      return
    }
    setError('')
    try {
      await createShelf(userId, name.trim())
      setName('')
      onCreated()
    } catch (err) {
      setError(err.apiMessage ?? 'Could not create the shelf. Please try again.')
    }
  }
  return (
    <form className="inline-form" onSubmit={submit} noValidate>
      <Field label="New shelf" error={error}>
        <input value={name} onChange={(e) => setName(e.target.value)} />
      </Field>
      <button type="submit">Create shelf</button>
    </form>
  )
}

export function ShelvesPage({ userId, onOpen }) {
  const { status, data, error, reload } = useFetch(`/api/users/${userId}/shelves`)
  const [pick, setPick] = useState(null)
  if (status !== 'ok' && status !== 'error') return <Loading what="shelves" />
  if (status === 'error') return <ErrorNote>Could not load shelves: {error.message}</ErrorNote>
  const shelves = data ?? []
  const current = shelves.find((s) => s.id === pick) ?? shelves[0]
  return (
    <div className="stack">
      <div className="row between">
        <h1>My shelves</h1>
        <a href={shelvesExportUrl(userId)} download={`shelves-${userId}.csv`}>Export as CSV</a>
      </div>
      {shelves.length === 0 ? (
        <Empty>No shelves yet. Create one below.</Empty>
      ) : (
        <>
          <div role="tablist" aria-label="Shelves" className="tabs">
            {shelves.map((s) => (
              <button
                key={s.id} type="button" role="tab" aria-selected={s.id === current.id}
                onClick={() => setPick(s.id)}
              >
                {s.name}
              </button>
            ))}
          </div>
          <div role="tabpanel" aria-label={current.name}>
            <ShelfBooks key={current.id} shelfId={current.id} shelves={shelves} editable onOpen={onOpen} />
          </div>
        </>
      )}
      <NewShelf userId={userId} onCreated={reload} />
    </div>
  )
}
