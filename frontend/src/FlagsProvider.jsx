import { useCallback, useEffect, useMemo, useState } from 'react'
import { fetchJSON } from './api.js'
import { FlagsContext } from './flagsContext.js'

// Loads /api/flags once, and again when reload() is called.
export function FlagsProvider({ children }) {
  const [flags, setFlags] = useState({})
  const [version, setVersion] = useState(0)
  const reload = useCallback(() => setVersion((v) => v + 1), [])

  useEffect(() => {
    const controller = new AbortController()
    fetchJSON('/api/flags', controller.signal)
      .then((body) => setFlags(body?.flags && typeof body.flags === 'object' ? body.flags : {}))
      .catch((err) => {
        if (err.name !== 'AbortError') setFlags({})
      })
    return () => controller.abort()
  }, [version])

  const value = useMemo(() => ({ flags, reload }), [flags, reload])
  return <FlagsContext.Provider value={value}>{children}</FlagsContext.Provider>
}
