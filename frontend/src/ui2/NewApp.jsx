import { useCallback, useEffect, useState } from 'react'
import './ui2.css'
import { AddBookPage } from './AddBookPage.jsx'
import { BookDetail } from './BookDetail.jsx'
import { ChallengePage } from './ChallengePage.jsx'
import { Discover, TagBooks } from './Discover.jsx'
import { Home } from './Home.jsx'
import { ErrorNote, Empty, Loading } from './parts.jsx'
import { ReviewsPage } from './Reviews.jsx'
import { SearchResults } from './SearchResults.jsx'
import { ShelvesPage } from './ShelvesPage.jsx'
import { LoginPage } from './LoginPage.jsx'
import { SettingsPage } from './SettingsPage.jsx'
import { RegisterPage } from './RegisterPage.jsx'
import { useAuth } from './useAuth.js'
import { useUsers } from './useUsers.js'
import { useFlag, useFlagsLoaded } from '../flagsContext.js'
import { useFetch } from './useFetch.js'

const NAV = [
  ['home', 'Home'],
  ['shelves', 'My shelves'],
  ['reviews', 'Reviews'],
  ['challenge', 'Challenge'],
  ['discover', 'Discover'],
  ['add', 'Add a book'],
]

export const DEBOUNCE_MS = 300

function TopBar({ users, selected, onSelect, onSearch, onSignOut }) {
  const [input, setInput] = useState('')
  useEffect(() => {
    const timer = setTimeout(() => onSearch(input.trim()), DEBOUNCE_MS)
    return () => clearTimeout(timer)
  }, [input, onSearch])
  return (
    <header className="topbar">
      <span className="brand">Goodreads</span>
      <input
        type="search" className="search" aria-label="Search books" placeholder="Search title or author…"
        value={input} onChange={(e) => setInput(e.target.value)}
      />
      {onSignOut ? (
        <button type="button" className="secondary signout" onClick={onSignOut}>Sign out</button>
      ) : users.length > 0 && (
        <label className="user-picker">
          <span className="sr-only">User</span>
          <select aria-label="User" value={selected} onChange={(e) => onSelect(e.target.value)}>
            {users.map((u) => <option key={u.id} value={u.id}>{u.username}</option>)}
          </select>
        </label>
      )}
    </header>
  )
}

// Shows the running app version. Renders nothing while loading or when /api/version fails.
function VersionFooter() {
  const v = useFetch('/api/version')
  const version = v.status === 'ok' ? v.data?.version : null
  if (typeof version !== 'string' || version === '') return null
  return <footer className="app-footer">Version {version}</footer>
}

// The app shell for a loaded users state and the selected user's id.
function Shell({ users, selected, onSelect, onSignOut, user }) {
  const login = useFlag('login')
  const showSettings = login && !!user
  const versionFooter = useFlag('version-footer')
  // view: { page, bookId?, tag?, q?, from? }; `from` is the view a detail opened from.
  const [view, setView] = useState({ page: 'home' })

  const go = (page) => setView({ page })
  const open = (bookId) => setView((v) => ({ page: 'book', bookId, from: v.page === 'book' ? v.from : v }))
  const openTag = (tag) => setView((v) => ({ page: 'tag', tag, from: v.page === 'book' ? v.from : v }))
  const back = () => setView((v) => v.from ?? { page: 'home' })
  const search = useCallback((q) =>
    setView((v) => {
      if (q) return v.page === 'search' && v.q === q ? v : { page: 'search', q }
      return v.page === 'search' ? { page: 'home' } : v
    }), [])
  const navPage = view.page === 'book' || view.page === 'tag' || view.page === 'search' ? view.from?.page : view.page

  let body = null
  if (users.status === 'loading') body = <Loading what="users" />
  else if (users.status === 'error') body = <ErrorNote>Could not load users: {users.message}</ErrorNote>
  else if (users.list.length === 0) body = <Empty>No users yet.</Empty>
  else if (selected) {
    if (view.page === 'search') body = <SearchResults q={view.q} onOpen={open} />
    else if (view.page === 'book') {
      body = <BookDetail key={view.bookId} bookId={view.bookId} userId={selected} onBack={back} onOpen={open} onTag={openTag} />
    } else if (view.page === 'tag') body = <TagBooks key={view.tag} tag={view.tag} onOpen={open} onBack={back} />
    else if (view.page === 'shelves') body = <ShelvesPage key={selected} userId={selected} onOpen={open} />
    else if (view.page === 'reviews') body = <ReviewsPage key={selected} userId={selected} />
    else if (view.page === 'challenge') body = <ChallengePage key={selected} userId={selected} />
    else if (view.page === 'discover') body = <Discover key={selected} userId={selected} onOpen={open} onTag={openTag} />
    else if (view.page === 'add') body = <AddBookPage />
    else if (view.page === 'settings' && showSettings) body = <SettingsPage user={user} />
    else body = <Home key={selected} userId={selected} onOpen={open} />
  }

  return (
    <div data-ui="v2" className="shell">
      <TopBar users={users.list} selected={selected} onSelect={onSelect} onSearch={search} onSignOut={onSignOut} />
      <nav className="nav" aria-label="Main">
        {(showSettings ? [...NAV, ['settings', 'Settings']] : NAV).map(([key, label]) => (
          <button
            key={key} type="button" aria-current={navPage === key ? 'page' : undefined}
            onClick={() => go(key)}
          >
            {label}
          </button>
        ))}
      </nav>
      <main className="main">{body}</main>
      {versionFooter && <VersionFooter />}
    </div>
  )
}

// Behind the `login` flag: the signed-in user replaces the user picker.
function AuthedApp() {
  const { status, user, message, signedInAs, signOut } = useAuth()
  const [authPage, setAuthPage] = useState('login')
  if (status === 'checking') {
    return <div data-ui="v2" className="shell"><main className="main"><Loading what="your account" /></main></div>
  }
  if (status === 'error') {
    return <div data-ui="v2" className="shell"><main className="main"><ErrorNote>Could not load your account: {message}</ErrorNote></main></div>
  }
  if (status === 'anon') {
    return (
      <div data-ui="v2" className="shell">
        {authPage === 'register'
          ? <RegisterPage onSignedIn={(u) => { setAuthPage('login'); signedInAs(u) }} onShowLogin={() => setAuthPage('login')} />
          : <LoginPage onSignedIn={(u) => { setAuthPage('login'); signedInAs(u) }} onShowRegister={() => setAuthPage('register')} />}
      </div>
    )
  }
  return <Shell users={{ status: 'ok', list: [user] }} selected={String(user.id)} onSelect={() => {}} onSignOut={signOut} user={user} />
}

function PickerApp() {
  const { users, selected, select } = useUsers()
  return <Shell users={users} selected={selected} onSelect={select} />
}

export function NewApp() {
  const loaded = useFlagsLoaded()
  const login = useFlag('login')
  // Wait for the flags so the picker path never calls the API of a login-gated app.
  if (!loaded) return <div data-ui="v2" className="shell"><main className="main"><Loading what="app" /></main></div>
  return login ? <AuthedApp /> : <PickerApp />
}
