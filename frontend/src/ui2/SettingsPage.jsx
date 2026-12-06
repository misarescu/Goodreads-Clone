import { useState } from 'react'
import { changePassword } from '../api.js'
import { ErrorNote, Field } from './parts.jsx'

const EMPTY = { current: '', next: '', confirm: '' }

// Shows the signed-in username and a change-password form.
export function SettingsPage({ user }) {
  const [values, setValues] = useState(EMPTY)
  const [errors, setErrors] = useState({})
  const [formError, setFormError] = useState('')
  const [success, setSuccess] = useState(false)
  const [busy, setBusy] = useState(false)
  const set = (f) => (e) => setValues((v) => ({ ...v, [f]: e.target.value }))

  const submit = async (e) => {
    e.preventDefault()
    setFormError('')
    setSuccess(false)
    const errs = {}
    if (values.current === '') errs.current = 'Current password is required.'
    if (values.next === '') errs.next = 'New password is required.'
    if (values.confirm !== values.next) errs.confirm = 'Passwords do not match.'
    setErrors(errs)
    if (Object.keys(errs).length > 0) return
    setBusy(true)
    try {
      await changePassword(values.current, values.next)
      setValues(EMPTY)
      setSuccess(true)
    } catch (err) {
      setFormError(err.apiMessage ?? 'Could not change the password. Please try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="stack">
      <h1>Settings</h1>
      <p>Signed in as <strong>{user.username}</strong></p>
      <h2>Change password</h2>
      {formError && <ErrorNote>{formError}</ErrorNote>}
      {success && <p role="status">Password changed.</p>}
      <form className="form" onSubmit={submit} noValidate>
        <Field label="Current password" error={errors.current}>
          <input type="password" autoComplete="current-password" value={values.current} onChange={set('current')} />
        </Field>
        <Field label="New password" error={errors.next}>
          <input type="password" autoComplete="new-password" value={values.next} onChange={set('next')} />
        </Field>
        <Field label="Confirm new password" error={errors.confirm}>
          <input type="password" autoComplete="new-password" value={values.confirm} onChange={set('confirm')} />
        </Field>
        <button type="submit" disabled={busy}>{busy ? 'Saving…' : 'Change password'}</button>
      </form>
    </section>
  )
}
