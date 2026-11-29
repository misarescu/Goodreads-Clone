import { createContext, useContext } from 'react'

export const FlagsContext = createContext({ flags: {}, reload: () => {} })

// Whether a feature flag is on. False while the flags load or when they failed to.
export function useFlag(key) {
  return useContext(FlagsContext).flags[key] === true
}

// Reloads the flags, e.g. after the user (the evaluation context) changed.
export function useReloadFlags() {
  return useContext(FlagsContext).reload
}

// Remembers the selected user's email for flag targeting (the gr_user cookie).
export function setFlagUser(email) {
  const base = 'gr_user=' + (email || '') + '; Path=/; SameSite=Lax'
  document.cookie = email ? base + '; Max-Age=31536000' : base + '; Max-Age=0'
}
