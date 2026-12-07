import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import App from '../App.jsx'
import { FlagsProvider } from '../FlagsProvider.jsx'

const json = (body, status = 200) =>
  Promise.resolve({ ok: status < 400, status, json: () => Promise.resolve(body) })
const alice = { id: 5, username: 'alice', email: 'a@x.io' }

function setup({ login = true, me = () => json(alice), extra = {} } = {}) {
  fetch.mockImplementation((url, opts) => {
    const key = `${opts?.method ?? 'GET'} ${url}`
    for (const [pattern, fn] of Object.entries(extra)) if (key.startsWith(pattern)) return fn(url, opts)
    if (url === '/api/flags') return json({ flags: { login } })
    if (url === '/api/auth/me') return me(url, opts)
    if (url === '/api/users') return json([{ id: 1, username: 'zed', email: 'z@x.io' }])
    return new Promise(() => {})
  })
  render(<FlagsProvider><App /></FlagsProvider>)
}
const type = (label, value) => fireEvent.change(screen.getByLabelText(label), { target: { value } })

beforeEach(() => {
  localStorage.clear()
  vi.stubGlobal('fetch', vi.fn())
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('auth gate', () => {
  it('shows the login page with no token', async () => {
    setup()
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeTruthy()
    expect(fetch.mock.calls.some(([u]) => u === '/api/auth/me')).toBe(false)
    expect(screen.queryByLabelText('User')).toBeNull()
  })

  it('renders the app for a valid token, with the user in place of the picker and a Sign out button', async () => {
    localStorage.setItem('gr_token', 'tok')
    setup({ extra: { 'GET /api/users/5/shelves': () => json({ shelves: [], total: 0 }) } })
    expect(await screen.findByRole('button', { name: 'Sign out' })).toBeTruthy()
    expect(screen.queryByLabelText('User')).toBeNull()
    const me = fetch.mock.calls.find(([u]) => u === '/api/auth/me')
    expect(me[1].headers.Authorization).toBe('Bearer tok')
    await waitFor(() => expect(document.cookie).toContain('gr_user=a@x.io'))
    await waitFor(() => expect(fetch.mock.calls.some(([u]) => u === '/api/users/5/recommendations')).toBe(true))
    expect(fetch.mock.calls.some(([u]) => u === '/api/users')).toBe(false)
  })

  it('shows the login page and clears the token when /me answers 401', async () => {
    localStorage.setItem('gr_token', 'stale')
    setup({ me: () => json(null, 401) })
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeTruthy()
    expect(localStorage.getItem('gr_token')).toBeNull()
  })

  it('returns to login when any call gets a 401, and Sign out ends the session', async () => {
    localStorage.setItem('gr_token', 'tok')
    setup({ extra: { 'GET /api/users/5/recommendations': () => json(null, 401) } })
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeTruthy()
    expect(localStorage.getItem('gr_token')).toBeNull()
  })

  it('signs out', async () => {
    localStorage.setItem('gr_token', 'tok')
    setup({ extra: { 'POST /api/auth/logout': () => json(null, 204) } })
    fireEvent.click(await screen.findByRole('button', { name: 'Sign out' }))
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeTruthy()
    expect(localStorage.getItem('gr_token')).toBeNull()
    const out = fetch.mock.calls.find(([u]) => u === '/api/auth/logout')
    expect(out[1].headers.Authorization).toBe('Bearer tok')
  })

  it('keeps the user picker when the flag is off', async () => {
    setup({ login: false })
    expect((await screen.findByLabelText('User')).value).toBe('1')
    expect(screen.queryByRole('button', { name: 'Sign out' })).toBeNull()
    expect(fetch.mock.calls.some(([u]) => u === '/api/auth/me')).toBe(false)
  })
})

describe('login page', () => {
  it('validates, shows an inline error for bad credentials, then signs in', async () => {
    setup({
      extra: {
        'POST /api/auth/login': (_u, opts) =>
          JSON.parse(opts.body).password === 'good'
            ? json({ token: 'new', user: alice })
            : json({ Error: 'invalid credentials' }, 401),
      },
    })
    await screen.findByRole('heading', { name: 'Sign in' })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(screen.getByText('Username is required.')).toBeTruthy()
    expect(screen.getByText('Password is required.')).toBeTruthy()
    type('Username', 'alice')
    type('Password', 'bad')
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('Invalid username or password.')).toBeTruthy()
    type('Password', 'good')
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByRole('button', { name: 'Sign out' })).toBeTruthy()
    expect(localStorage.getItem('gr_token')).toBe('new')
  })

  it('links to register and back', async () => {
    setup()
    fireEvent.click(await screen.findByRole('link', { name: 'Register' }))
    expect(screen.getByRole('heading', { name: 'Create an account' })).toBeTruthy()
    fireEvent.click(screen.getByRole('link', { name: 'Sign in' }))
    expect(screen.getByRole('heading', { name: 'Sign in' })).toBeTruthy()
  })
})

describe('register page', () => {
  it('checks the confirmation, shows a taken username inline, then registers', async () => {
    let taken = true
    setup({
      extra: {
        'POST /api/auth/register': () =>
          taken ? json({ Error: 'username already taken' }, 409) : json({ token: 'reg', user: alice }, 201),
      },
    })
    fireEvent.click(await screen.findByRole('link', { name: 'Register' }))
    type('Username', 'alice')
    type('Password', 'pw123456')
    type('Confirm password', 'other')
    fireEvent.click(screen.getByRole('button', { name: 'Register' }))
    expect(screen.getByText('Passwords do not match.')).toBeTruthy()
    type('Confirm password', 'pw123456')
    fireEvent.click(screen.getByRole('button', { name: 'Register' }))
    expect(await screen.findByText('username already taken')).toBeTruthy()
    taken = false
    fireEvent.click(screen.getByRole('button', { name: 'Register' }))
    expect(await screen.findByRole('button', { name: 'Sign out' })).toBeTruthy()
    expect(localStorage.getItem('gr_token')).toBe('reg')
  })

  it('shows the Sign in page after registering and then signing out', async () => {
    setup({
      extra: {
        'POST /api/auth/register': () => json({ token: 'reg', user: alice }, 201),
        'POST /api/auth/logout': () => json(null, 204),
        'GET /api/users/5/shelves': () => json({ shelves: [], total: 0 }),
      },
    })
    fireEvent.click(await screen.findByRole('link', { name: 'Register' }))
    type('Username', 'alice')
    type('Password', 'pw123456')
    type('Confirm password', 'pw123456')
    fireEvent.click(screen.getByRole('button', { name: 'Register' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Sign out' }))
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Register' })).toBeTruthy()
    expect(screen.queryByText('Create an account')).toBeNull()
  })
})

describe('settings tab', () => {
  const openSettings = async (extra = {}) => {
    localStorage.setItem('gr_token', 'tok')
    setup({ extra: { 'GET /api/users/5/shelves': () => json({ shelves: [], total: 0 }), ...extra } })
    fireEvent.click(await screen.findByRole('button', { name: 'Settings' }))
    await screen.findByRole('heading', { name: 'Settings' })
  }

  it('is hidden when signed out or the flag is off', async () => {
    setup({ login: false })
    await screen.findByLabelText('User')
    expect(screen.queryByRole('button', { name: 'Settings' })).toBeNull()
  })

  it('shows the username and validates the form', async () => {
    await openSettings()
    expect(screen.getByText('alice')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Change password' }))
    expect(screen.getByText('Current password is required.')).toBeTruthy()
    expect(screen.getByText('New password is required.')).toBeTruthy()
    type('Current password', 'old')
    type('New password', 'newpass12')
    type('Confirm new password', 'different')
    fireEvent.click(screen.getByRole('button', { name: 'Change password' }))
    expect(screen.getByText('Passwords do not match.')).toBeTruthy()
    expect(fetch.mock.calls.some(([u]) => u === '/api/auth/password')).toBe(false)
  })

  it('shows the API error, then success and clears the fields', async () => {
    let ok = false
    await openSettings({
      'POST /api/auth/password': () => (ok ? json(null, 204) : json({ Error: 'wrong password' }, 403)),
    })
    type('Current password', 'old')
    type('New password', 'newpass12')
    type('Confirm new password', 'newpass12')
    fireEvent.click(screen.getByRole('button', { name: 'Change password' }))
    expect(await screen.findByText('wrong password')).toBeTruthy()
    ok = true
    fireEvent.click(screen.getByRole('button', { name: 'Change password' }))
    expect(await screen.findByText('Password changed.')).toBeTruthy()
    expect(screen.getByLabelText('Current password').value).toBe('')
    expect(screen.getByLabelText('New password').value).toBe('')
    expect(screen.getByLabelText('Confirm new password').value).toBe('')
    const call = fetch.mock.calls.filter(([u]) => u === '/api/auth/password').pop()
    expect(JSON.parse(call[1].body)).toEqual({ current_password: 'old', new_password: 'newpass12' })
    expect(call[1].headers.Authorization).toBe('Bearer tok')
  })
})
