import { useState } from 'react'
import { register } from '../api.js'
import { ErrorNote, Field } from './parts.jsx'

// Account creation. Signs the new user in; onSignedIn(user) runs once the token is stored.
export function RegisterPage({ onSignedIn, onShowLogin }) {
  const [values, setValues] = useState({ username: '', password: '', confirm: '' })
  const [errors, setErrors] = useState({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const set = (f) => (e) => setValues((v) => ({ ...v, [f]: e.target.value }))

  const submit = async (e) => {
    e.preventDefault()
    setFormError('')
    const errs = {}
    if (values.username.trim() === '') errs.username = 'Username is required.'
    if (values.password === '') errs.password = 'Password is required.'
    if (values.confirm !== values.password) errs.confirm = 'Passwords do not match.'
    setErrors(errs)
    if (Object.keys(errs).length > 0) return
    setBusy(true)
    try {
      onSignedIn(await register(values.username.trim(), values.password))
    } catch (err) {
      if (err.status === 409) setErrors({ username: err.apiMessage ?? 'That username is taken.' })
      else setFormError(err.apiMessage ?? 'Could not register. Please try again.')
      setBusy(false)
    }
  }

  return (
    <main className="main stack">
      <h1>Create an account</h1>
      {formError && <ErrorNote>{formError}</ErrorNote>}
      <form className="form" onSubmit={submit} noValidate>
        <Field label="Username" error={errors.username}>
          <input autoComplete="username" value={values.username} onChange={set('username')} />
        </Field>
        <Field label="Password" error={errors.password}>
          <input type="password" autoComplete="new-password" value={values.password} onChange={set('password')} />
        </Field>
        <Field label="Confirm password" error={errors.confirm}>
          <input type="password" autoComplete="new-password" value={values.confirm} onChange={set('confirm')} />
        </Field>
        <button type="submit" disabled={busy}>{busy ? 'Creating…' : 'Register'}</button>
      </form>
      <p>Already have an account? <a href="#login" onClick={(e) => { e.preventDefault(); onShowLogin() }}>Sign in</a></p>
    </main>
  )
}
