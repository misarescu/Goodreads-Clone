# Goodreads Clone API

REST API for the Goodreads Clone application.

## Base URL
```
http://localhost:8080
```

Requests use `{{baseUrl}}` from the `ci` environment. `mise run e2e` runs the
suite against `E2E_BASE_URL` (default `http://localhost:8080`) and writes JUnit
results to `E2E_RESULTS` (default `api/e2e-results.xml`); the factory runs it
the same way against a stage.

### Repeatable runs

The suite can run any number of times against a server that keeps its data:

- `collection.bru` sets a per-run token (`runId`, from `Date.now()`) once; every
  unique value (ISBN, email, username, shelf name, tag) includes `{{runId}}`.
- Requests never use fixed IDs: each create request saves the ID it returns
  (`userId`, `bookId`, `shelfId`, `shelf2Id`) with `bru.setVar`, and later
  requests in the folder use it.
- Each folder creates what it needs (the Reviews and Shelves folders start with
  Setup User and Setup Book) and ends by deleting it, in a valid order, so a
  run leaves nothing behind. Requests run in `seq` order within a folder.

### Assertions

Every request asserts what its `docs` block promises:

- `assert { res.status: eq N }` checks the status code.
- A `tests` block checks the body: a create echoes what it sent and returns an
  `id`, a get returns the requested resource (compare against the saved
  `userId`, `bookId`, ...), a list returns an array (the search also
  `total`, `limit`, `offset`).
- Each delete is followed by a get of the same resource that must answer 404.
- Negative cases cover the errors the docs name: 400 for an invalid body or ID,
  404 for a deleted resource, 409 for a duplicate (a book added to a shelf
  twice). Invalid IDs are non-numeric (`abc`); "unknown" resources are ones
  the run just deleted, never a fixed number.

### Issue tags

A request that checks behaviour an issue added carries that issue's key in its
name, for example `gc-65 List books by tag`, so a failure points to the issue.
Requests that predate this convention need no tag.

## API Endpoints

### Health
- `GET /api/health` - Liveness: `{"status":"ok"}`, does not touch the database
- `GET /api/ready` - Readiness: 200 `{"status":"ready"}` when the database answers a ping, else 503 `{"status":"unavailable"}`

### Users
- `POST /api/users` - Create a new user
- `GET /api/users/{id}` - Get user by ID
- `GET /api/users?email={email}` - Get user by email
- `GET /api/users?username={username}` - Get user by username
- `GET /api/users?limit={limit}&offset={offset}` - List users (paginated)
- `PUT /api/users/{id}` - Update user
- `DELETE /api/users/{id}` - Delete user

### Auth (behind the `login` feature flag; 404 while the flag is off)
Client-agnostic: the web and mobile apps use the same bearer-token contract. A token is 32 random bytes, base64url-encoded, valid for 30 days; only its SHA-256 is stored. Send it as `Authorization: Bearer <token>`.
- `POST /api/auth/register` `{"username","password"}` - the username must be non-empty and unique, the password at least 8 characters (at most 72 bytes). The user gets the placeholder email `<username>@users.local`. `201 {"token","expires_at","user"}`; 400 invalid input, 409 username taken
- `POST /api/auth/login` `{"username","password"}` - `200 {"token","expires_at","user"}`; any failure is the same generic `401 {"Error":"invalid credentials"}`
- `POST /api/auth/logout` - needs the bearer token, deletes that session, `204`; 401 without a valid token
- `GET /api/auth/me` - the user of the bearer token, 401 otherwise

With the flag on, `POST /api/users` takes `{"email","username","password"}` (hashed with bcrypt by the server). The legacy `{"email","username","password_hash"}` body is still accepted as a temporary compatibility path (the hash is stored as sent, without server-side hashing or the password policy); when both `password` and `password_hash` are sent, `password` wins, and a `password_hash` body missing email or username gets 400.

### Books
- `POST /api/books` - Create a new book
- `GET /api/books/count` - Get the number of books in the catalog. Returns `200 OK` with `Content-Type: application/json` and `{"book_count": <number>}`.
- `GET /api/books/{id}` - Get book by ID
- `GET /api/books?isbn={isbn}` - Get book by ISBN
- `GET /api/books?limit={limit}&offset={offset}` - List books (paginated). Also `?tag={tag}` lists only the books carrying a tag. Returns a JSON array; every book has `tags`, `average_rating` (one decimal, `null` without reviews) an integer `review_count` (`0` without reviews) and a boolean `is_new` (`true` when the book was added in the last 30 days, always present)
- `GET /api/books/search?q={query}&limit={limit}&offset={offset}` - Full-text search (FTS5) over title and author, ranked by bm25 with title weighted higher; the last word is a prefix match. Filters in `q`: `author:<word>`, `lang:<code>` (e.g. `q=hobbit author:tolkien lang:en`). Returns `{"books": [...], "total": N, "limit": N, "offset": N}`; a query with no searchable word or `author:` filter gets 400
- `PUT /api/books/{id}` - Update book
- `DELETE /api/books/{id}` - Delete book

### Shelves
- `POST /api/shelves` - Create a custom shelf
- `GET /api/shelves/{id}` - Get shelf by ID
- `GET /api/users/{userID}/shelves` - List a page of shelves for a user (`limit`, `offset`; returns `shelves`, `total`, `limit`, `offset`)
- `GET /api/users/{userID}/shelves?name={name}` - Get specific shelf by name
- `PUT /api/shelves/{id}` - Update shelf name (custom shelves only)
- `DELETE /api/shelves/{id}` - Delete shelf (custom shelves only)

### Reviews
- `POST /api/books/{id}/reviews` - Create the user's review of a book, or replace it
- `GET /api/books/{id}/reviews` - List a book's reviews (`sort`, `min_rating`, pagination)
- `GET /api/books/{id}/ratings` - How the book's ratings are spread: `{"book_id": 12, "review_count": 3, "average_rating": 4.3, "stars": {"1": 0, "2": 0, "3": 0, "4": 2, "5": 1}}`. `stars` always has the keys `"1"` to `"5"` (reviews with that rating, 0 when none); `review_count` is their sum; `review_count` and `average_rating` (one decimal, `null` without reviews) equal those of `GET /api/books/{id}`. 404 `{"Error":"resource not found"}` for an unknown book, 400 `{"Error":"invalid book ID"}` for a non-numeric ID
- `DELETE /api/books/{id}/reviews/{userID}` - Delete a user's review
- `GET /api/users/{id}/reviews` - List a user's reviews

## Response Format

All API responses follow a consistent envelope structure:

### Success Response
```json
{
  "data": { ... }
}
```

### Error Response
```json
{
  "error": "error message"
}
```

## Pagination

List endpoints support pagination via query parameters:
- `limit` - Number of items to return (default: 20, max: 100)
- `offset` - Number of items to skip (default: 0)

Example:
```
GET /api/users?limit=50&offset=100
```

## Default Shelves

When a user is created, they can have 4 default shelves created:
1. To Read
2. Currently Reading
3. Finished
4. DNF (Did Not Finish)

Default shelves cannot be updated or deleted.

## Date Format

All dates use RFC3339 format:
```
2006-01-02T15:04:05Z07:00
```

## Status Codes

- `200 OK` - Successful GET/PUT request
- `201 Created` - Successful POST request
- `204 No Content` - Successful DELETE request
- `400 Bad Request` - Invalid request body or parameters
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

## Testing with Bruno

This directory contains Bruno collection files for testing all API endpoints.

1. Open Bruno
2. Open this collection (api/ directory)
3. Navigate through the folders: Users, Books, Shelves
4. Run individual requests or use the collection runner

## Environment Variables

Configure the server with these environment variables:
- `DATABASE_PATH` - Path to SQLite database (default: `goodreads.db`)
- `SERVER_ADDR` - Server address (default: `:8080`)

## Authentication

With the `login` flag on, every `/api/**` request except `/api/health`, `/api/ready`, `/api/version`, `/api/flags`, `POST /api/auth/register` and `POST /api/auth/login` (and `/ofrep/v1/`, the static frontend) needs `Authorization: Bearer <token>` and gets `401 {"Error":"unauthorized"}` with `WWW-Authenticate: Bearer` otherwise. With the flag off nothing changes. `collection.bru` registers a user once per run and sends its token on every request.
