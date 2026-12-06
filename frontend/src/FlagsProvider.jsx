import { useCallback, useEffect, useMemo, useState } from 'react'
import { fetchJSON } from './api.js'
import { FlagsContext } from './flagsContext.js'

// Loads /api/flags once, and again when reload() is called.
export function FlagsProvider({ children }) {
  const [flags, setFlags] = useState({})
  const [loaded, setLoaded] = useState(false)
  const [version, setVersion] = useState(0)
  const reload = useCallback(() => setVersion((v) => v + 1), [])

  useEffect(() => {
    const controller = new AbortController()
    fetchJSON('/api/flags', controller.signal)
      .then((body) => setFlags(body?.flags && typeof body.flags === 'object' ? body.flags : {}))
      .catch((err) => {
        if (err.name !== 'AbortError') setFlags({})
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoaded(true)
      })
    return () => controller.abort()
  }, [version])

  const value = useMemo(() => ({ flags, loaded, reload }), [flags, loaded, reload])
  return <FlagsContext.Provider value={value}>{children}</FlagsContext.Provider>
}
