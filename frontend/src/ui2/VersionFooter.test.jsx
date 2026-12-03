import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import App from '../App.jsx'
import { FlagsProvider } from '../FlagsProvider.jsx'

const json = (body, status = 200) =>
  Promise.resolve({ ok: status < 400, status, json: () => Promise.resolve(body) })

function setup({ flag, version }) {
  fetch.mockImplementation((url) => {
    if (url === '/api/flags') return json({ flags: { 'version-footer': flag } })
    if (url === '/api/version') return version()
    if (url === '/api/users') return json([{ id: 1, username: 'alice', email: 'a@x.io' }])
    return new Promise(() => {})
  })
  render(<FlagsProvider><App /></FlagsProvider>)
}

beforeEach(() => vi.stubGlobal('fetch', vi.fn()))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('version footer', () => {
  it('shows the version when the flag is on', async () => {
    setup({ flag: true, version: () => json({ version: '1.2.3' }) })
    expect(await screen.findByText('Version 1.2.3')).toBeTruthy()
  })

  it('shows nothing when the flag is off and does not fetch the version', async () => {
    setup({ flag: false, version: () => json({ version: '1.2.3' }) })
    await screen.findByLabelText('User')
    expect(screen.queryByText(/Version/)).toBeNull()
    expect(fetch.mock.calls.some((c) => c[0] === '/api/version')).toBe(false)
  })

  it('shows nothing extra when /api/version fails', async () => {
    setup({ flag: true, version: () => json({}, 500) })
    await waitFor(() => expect(fetch.mock.calls.some((c) => c[0] === '/api/version')).toBe(true))
    await screen.findByLabelText('User')
    expect(screen.queryByText(/Version/)).toBeNull()
    expect(document.querySelector('footer')).toBeNull()
  })
})
