import { useState } from 'react'
import { createBook } from '../api.js'
import { ErrorNote, Field } from './parts.jsx'

const EMPTY = { title: '', author: '', pageCount: '', isbn: '', releaseDate: '', language: '', coverUrl: '' }

function toRequest(v) {
  const body = { title: v.title.trim(), author: v.author.trim() }
  if (v.pageCount.trim() !== '') body.page_count = Number(v.pageCount)
  if (v.isbn.trim() !== '') body.isbn = v.isbn.trim()
  if (v.releaseDate !== '') body.release_date = `${v.releaseDate}T00:00:00Z`
  if (v.language.trim() !== '') body.language = v.language.trim()
  if (v.coverUrl.trim() !== '') body.cover_url = v.coverUrl.trim()
  return body
}

export function AddBookPage() {
  const [values, setValues] = useState(EMPTY)
  const [errors, setErrors] = useState({})
  const [formError, setFormError] = useState('')
  const [saving, setSaving] = useState(false)
  const [added, setAdded] = useState(null)
  const set = (f) => (e) => setValues((v) => ({ ...v, [f]: e.target.value }))

  const submit = async (e) => {
    e.preventDefault()
    setAdded(null)
    setFormError('')
    const errs = {}
    if (values.title.trim() === '') errs.title = 'Title is required.'
    if (values.author.trim() === '') errs.author = 'Author is required.'
    if (values.pageCount.trim() !== '' && !/^[1-9]\d*$/.test(values.pageCount.trim())) {
      errs.pageCount = 'Page count must be a whole number.'
    }
    setErrors(errs)
    if (Object.keys(errs).length > 0) return
    setSaving(true)
    try {
      const book = await createBook(toRequest(values))
      setAdded(book?.title ?? values.title.trim())
      setValues(EMPTY)
    } catch (err) {
      setFormError(err.apiMessage ?? 'Could not add the book. Please try again.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="stack">
      <h1>Add a book</h1>
      {added && <p role="status" className="success">Added {added}</p>}
      {formError && <ErrorNote>{formError}</ErrorNote>}
      <form className="form" onSubmit={submit} noValidate>
        <Field label="Title" error={errors.title}><input value={values.title} onChange={set('title')} /></Field>
        <Field label="Author" error={errors.author}><input value={values.author} onChange={set('author')} /></Field>
        <Field label="Page count" error={errors.pageCount}>
          <input type="number" min="1" value={values.pageCount} onChange={set('pageCount')} />
        </Field>
        <Field label="ISBN"><input value={values.isbn} onChange={set('isbn')} /></Field>
        <Field label="Release date"><input type="date" value={values.releaseDate} onChange={set('releaseDate')} /></Field>
        <Field label="Language"><input value={values.language} onChange={set('language')} /></Field>
        <Field label="Cover URL"><input value={values.coverUrl} onChange={set('coverUrl')} /></Field>
        <button type="submit" disabled={saving}>{saving ? 'Saving…' : 'Add book'}</button>
      </form>
    </div>
  )
}
