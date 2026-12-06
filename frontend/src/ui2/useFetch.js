import { useCallback, useEffect, useState } from 'react'
import { fetchJSON } from '../api.js'

// Loads a JSON url (skipped when url is falsy). Data from an earlier url or
// reload counts as loading. reload() fetches again.
export function useFetch(url, fetcher = fetchJSON) {
  const [state, setState] = useState({ url: null, n: 0, status: 'loading' })
  const [n, setN] = useState(0)

  useEffect(() => {
    if (!url) return undefined
    const controller = new AbortController()
    fetcher(url, controller.signal)
      .then((data) => setState({ url, n, status: 'ok', data }))
      .catch((error) => {
        if (error.name !== 'AbortError') setState({ url, n, status: 'error', error })
      })
    return () => controller.abort()
  }, [url, n, fetcher])

  const reload = useCallback(() => setN((x) => x + 1), [])
  if (!url) return { status: 'idle', reload }
  if (state.url !== url || state.n !== n) return { status: 'loading', reload }
  return { status: state.status, data: state.data, error: state.error, reload }
}
