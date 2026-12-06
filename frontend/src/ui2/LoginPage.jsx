import { useState } from 'react'
import { login } from '../api.js'
import { ErrorNote, Field } from './parts.jsx'

// Username + password sign-in. onSignedIn(user) runs once the token is stored.
export function LoginPage({ onSignedIn, onShowRegister }) {
  const [values, setValues] = useState({ username: '', password: '' })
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
    setErrors(errs)
    if (Object.keys(errs).length > 0) return
    setBusy(true)
    try {
      onSignedIn(await login(values.username.trim(), values.password))
    } catch (err) {
      setFormError(err.status === 401 ? 'Invalid username or password.' : 'Could not sign in. Please try again.')
      setBusy(false)
    }
  }

  return (
    <main className="main stack">
      <h1>Sign in</h1>
      {formError && <ErrorNote>{formError}</ErrorNote>}
      <form className="form" onSubmit={submit} noValidate>
        <Field label="Username" error={errors.username}>
          <input autoComplete="username" value={values.username} onChange={set('username')} />
        </Field>
        <Field label="Password" error={errors.password}>
          <input type="password" autoComplete="current-password" value={values.password} onChange={set('password')} />
        </Field>
        <button type="submit" disabled={busy}>{busy ? 'Signing in…' : 'Sign in'}</button>
      </form>
      <p>No account? <a href="#register" onClick={(e) => { e.preventDefault(); onShowRegister() }}>Register</a></p>
    </main>
  )
}
