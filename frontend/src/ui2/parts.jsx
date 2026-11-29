import { useState } from 'react'

export function Loading({ what }) {
  return <p className="muted" role="status">Loading {what}…</p>
}

export function ErrorNote({ children }) {
  return <p role="alert" className="error">{children}</p>
}

export function Empty({ children }) {
  return <p className="empty">{children}</p>
}

// Average rating as five stars with the number as text.
export function Stars({ value }) {
  if (value == null) return <span className="muted">No ratings yet</span>
  const full = Math.round(value)
  return (
    <span className="stars" role="img" aria-label={`${value.toFixed(1)} out of 5 stars`}>
      {'★'.repeat(full)}
      <span className="stars-off">{'★'.repeat(5 - full)}</span>
      <span className="stars-num">{value.toFixed(1)}</span>
    </span>
  )
}

export function ProgressBar({ percent, label }) {
  const p = Math.max(0, Math.min(100, percent ?? 0))
  return (
    <div className="bar" role="progressbar" aria-label={label} aria-valuenow={p} aria-valuemin={0} aria-valuemax={100}>
      <div className="bar-fill" style={{ width: `${p}%` }} />
    </div>
  )
}

// Circular progress for the reading challenge.
export function Ring({ value, max, label }) {
  const r = 52
  const c = 2 * Math.PI * r
  const frac = max > 0 ? Math.min(1, value / max) : 0
  return (
    <svg className="ring" viewBox="0 0 120 120" role="img" aria-label={label}>
      <circle cx="60" cy="60" r={r} className="ring-track" />
      <circle
        cx="60" cy="60" r={r} className="ring-fill"
        strokeDasharray={c} strokeDashoffset={c * (1 - frac)} transform="rotate(-90 60 60)"
      />
      <text x="60" y="66" textAnchor="middle" className="ring-text">{value}/{max}</text>
    </svg>
  )
}

export function CoverImage({ title, url }) {
  const [failed, setFailed] = useState(null)
  if (!url || failed === url) {
    return (
      <div className="cover cover-placeholder" data-testid="cover-placeholder" aria-hidden="true">
        {title.slice(0, 1).toUpperCase()}
      </div>
    )
  }
  return (
    <img className="cover" src={url} alt={`Cover of ${title}`} loading="lazy" onError={() => setFailed(url)} />
  )
}

export function Chip({ children, onClick }) {
  return (
    <button type="button" className="chip" onClick={onClick}>{children}</button>
  )
}

// A labelled form field with an optional validation message.
export function Field({ label, error, children }) {
  return (
    <div className="field">
      <label className="field">
        <span className="field-label">{label}</span>
        {children}
      </label>
      {error && <span className="field-error" role="alert">{error}</span>}
    </div>
  )
}

// A book as a cover card; the title opens the book's detail.
export function BookCard({ book, onOpen, children }) {
  return (
    <li className="card">
      <CoverImage title={book.title} url={book.cover_url} />
      <div className="card-body">
        <button type="button" className="card-title" onClick={() => onOpen(book.bookId)}>
          {book.title}
        </button>
        <span className="muted">{book.author}</span>
        {book.average_rating !== undefined && <Stars value={book.average_rating} />}
        {children}
      </div>
    </li>
  )
}
