import { useCallback, useEffect, useState } from 'react'
import { fetchJSON } from '../api.js'
import { setFlagUser, useReloadFlags } from '../flagsContext.js'

// Loads the users and tracks the selected one; selecting a user also sets the
// flags' evaluation context (the gr_user cookie).
export function useUsers() {
  const [users, setUsers] = useState({ status: 'loading', list: [] })
  const [selected, setSelected] = useState('')
  const reloadFlags = useReloadFlags()

  useEffect(() => {
    const controller = new AbortController()
    fetchJSON('/api/users', controller.signal)
      .then((list) => {
        setUsers({ status: 'ok', list })
        if (list.length > 0) {
          setSelected(String(list[0].id))
          setFlagUser(list[0].email)
          reloadFlags()
        }
      })
      .catch((err) => {
        if (err.name !== 'AbortError') setUsers({ status: 'error', list: [], message: err.message })
      })
    return () => controller.abort()
  }, [reloadFlags])

  const select = useCallback(
    (id) => {
      setSelected(String(id))
      setFlagUser(users.list.find((u) => String(u.id) === String(id))?.email)
      reloadFlags()
    },
    [users.list, reloadFlags],
  )
  return { users, selected, select }
}
