import { useCallback, useEffect, useState } from 'react'
import { fetchJSON, fetchUserShelves } from '../api.js'

// Runs load(signal) for a key (skipped when key is falsy). Data from an earlier
// key or reload counts as loading. reload() loads again.
function useLoader(key, load) {
  const [state, setState] = useState({ key: null, n: 0, status: 'loading' })
  const [n, setN] = useState(0)

  useEffect(() => {
    if (!key) return undefined
    const controller = new AbortController()
    load(controller.signal)
      .then((data) => setState({ key, n, status: 'ok', data }))
      .catch((error) => {
        if (error.name !== 'AbortError') setState({ key, n, status: 'error', error })
      })
    return () => controller.abort()
    // eslint-disable-next-line react-hooks/exhaustive-deps -- load is derived from key
  }, [key, n])

  const reload = useCallback(() => setN((x) => x + 1), [])
  if (!key) return { status: 'idle', reload }
  if (state.key !== key || state.n !== n) return { status: 'loading', reload }
  return { status: state.status, data: state.data, error: state.error, reload }
}

// Loads a JSON url (skipped when url is falsy). Data from an earlier url or
// reload counts as loading. reload() fetches again.
// refreshKey (optional) loads again whenever it changes.
export function useFetch(url, fetcher = fetchJSON, refreshKey = 0) {
  return useLoader(url ? `${url}#${refreshKey}` : url, (signal) => fetcher(url, signal))
}

// Loads every shelf of a user (all pages); data is the array of shelves.
export function useUserShelves(userId) {
  return useLoader(userId ? `shelves:${userId}` : null, (signal) => fetchUserShelves(userId, signal))
}
