import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { FlagsProvider } from './FlagsProvider.jsx'
import { setFlagUser, useFlag } from './flagsContext.js'

function Probe() {
  return <p>{useFlag('new-thing') ? 'on' : 'off'}</p>
}

const respond = (body, ok = true) =>
  Promise.resolve({ ok, status: ok ? 200 : 500, json: () => Promise.resolve(body) })

beforeEach(() => vi.stubGlobal('fetch', vi.fn()))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('useFlag', () => {
  it('is false while loading', () => {
    fetch.mockReturnValue(new Promise(() => {}))
    render(<FlagsProvider><Probe /></FlagsProvider>)
    expect(screen.getByText('off')).toBeTruthy()
  })

  it('is true once /api/flags says so, loading the flags once', async () => {
    fetch.mockReturnValue(respond({ flags: { 'new-thing': true } }))
    render(<FlagsProvider><Probe /></FlagsProvider>)
    await screen.findByText('on')
    expect(fetch).toHaveBeenCalledTimes(1)
    expect(fetch.mock.calls[0][0]).toBe('/api/flags')
  })

  it('is false for an unknown flag', async () => {
    fetch.mockReturnValue(respond({ flags: {} }))
    render(<FlagsProvider><Probe /></FlagsProvider>)
    await waitFor(() => expect(fetch).toHaveBeenCalled())
    expect(screen.getByText('off')).toBeTruthy()
  })

  it('is false on error', async () => {
    fetch.mockReturnValue(respond({}, false))
    render(<FlagsProvider><Probe /></FlagsProvider>)
    await waitFor(() => expect(fetch).toHaveBeenCalled())
    expect(screen.getByText('off')).toBeTruthy()
  })
})

describe('setFlagUser', () => {
  it('sets the gr_user cookie to the email', () => {
    setFlagUser('a@b.c')
    expect(document.cookie).toContain('gr_user=a@b.c')
    setFlagUser('')
    expect(document.cookie).not.toContain('gr_user')
  })
})
