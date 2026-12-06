import { useCallback, useEffect, useState } from 'react'
import { fetchMe, getToken, logout, onUnauthorized } from '../api.js'
import { setFlagUser, useReloadFlags } from '../flagsContext.js'

// Tracks the signed-in user. status: 'checking' | 'anon' | 'ok' | 'error'.
// With a stored token it asks /api/auth/me; no token or a 401 means 'anon'.
// The user's email becomes the flags' evaluation context, as the user picker does.
export function useAuth() {
  const [state, setState] = useState(() => ({ status: getToken() ? 'checking' : 'anon', user: null }))
  const reloadFlags = useReloadFlags()

  useEffect(() => onUnauthorized(() => setState({ status: 'anon', user: null })), [])

  useEffect(() => {
    if (!getToken()) return undefined
    const controller = new AbortController()
    fetchMe(controller.signal)
      .then((user) => setState({ status: 'ok', user }))
      .catch((err) => {
        if (err.name === 'AbortError') return
        if (err.status === 401) setState({ status: 'anon', user: null })
        else setState({ status: 'error', user: null, message: err.message })
      })
    return () => controller.abort()
  }, [])

  const email = state.user?.email
  const signedIn = state.status === 'ok'
  useEffect(() => {
    if (!signedIn) return
    setFlagUser(email)
    reloadFlags()
  }, [signedIn, email, reloadFlags])

  const signedInAs = useCallback((user) => setState({ status: 'ok', user }), [])
  const signOut = useCallback(async () => {
    try {
      await logout()
    } catch {
      // the token is cleared locally regardless
    }
    setFlagUser(undefined)
    setState({ status: 'anon', user: null })
    reloadFlags()
  }, [reloadFlags])

  return { ...state, signedInAs, signOut }
}
