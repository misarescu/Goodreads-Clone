# Verify feature map: Goodreads Clone

## What the application is

A book-tracking web app (Goodreads-style): browse and search a book catalog, keep books on shelves with reading progress, write reviews, set a yearly reading challenge, and discover books by tag and recommendation. One single-page app (React) served by a Go backend; the page title area shows the brand "Goodreads".

## How to reach it

- Target `staging` (stage `staging` in `.factory/config.yaml`): `http://goodreads-stg.stages.svc.cluster.local`, reachable from the factory network only. Open `/` in a browser.
- Production (`http://goodreads.stages.svc.cluster.local`) is not a Verify target; treat it as production if you are pointed at it (read-only journeys only, see below).
- `/api/version` returns the running version as JSON; `/api/health` and `/api/ready` report health.

## How to sign in

When the `login` feature flag is off there is **no sign-in**; when it is on, see `features/login.md` (sign in or register, then a **Sign out** button replaces the **User** drop-down). In the flag-off mode the app has no login page, password or session. The top bar has a **User** drop-down (labelled "User") listing every user by username; the first user is selected on load. Everything the app shows (shelves, reviews, challenge, recommendations) is for the selected user. "Signing in" means: open `/` and see the top bar with the "Goodreads" brand, the "Search books" box, the **User** drop-down and the navigation **Main** (Home, My shelves, Reviews, Challenge, Discover, Add a book).

Credential (target `staging`): `$GOODREADS_USER` and `$GOODREADS_PASSWORD` are the verify credentials of the project's settings; together they are **the verify user**. Every journey that says "as the verify user" uses this account.

- With the `login` flag **on** (staging runs with it on): sign in on the **Sign in** page with `$GOODREADS_USER` as "Username" and `$GOODREADS_PASSWORD` as "Password". Do not register a new user for ordinary journeys; only `features/login.md` journey 2 registers a throwaway user (`verify-<date>-<random>`, at most one per run, never on production).
- With the flag **off**: there is no password; select the option equal to `$GOODREADS_USER` in the **User** drop-down. If the variable is unset or no such option exists, use the first user and say so in your report.

If your browser tool cannot read these variables, never paste the values into tool calls or reports: skip the journeys that need them and say so. `features/login.md` journey 1 needs no credential. Do not guess other variables. With the flag on, every `/api/` call needs the bearer token the app gets at sign-in (a request without a valid token is answered 401, which sends you back to **Sign in**). A target's mode shows on its first page: the **Sign in** heading (flag on) or the top bar with the **User** drop-down (flag off).

If the page shows "No users yet." the target has no users and user-specific journeys cannot run (users cannot be created from the UI).

## Data you may create and change

Only as the verify user `$GOODREADS_USER`, and name everything with a clear prefix such as `verify-<date>` so it can be found:

- Books (Add a book): there is no UI to delete a book; keep to one or two books per run, with the prefix in the title.
- Shelves (My shelves > New shelf): no UI delete; keep to one per run.
- Shelf progress and moves: undo by setting the progress back or moving the book back to the shelf it came from.
- Reviews: undo with "Delete my review".
- Reading challenge goal: no UI delete; if one already existed, restore the original goal by setting it again.

Journeys that write are marked **[writes]** and journeys that only read **[read-only]**. On production only run [read-only] journeys.

## Never touch

- Other users' data: do not post reviews or change shelves as any user other than the verify user.
- Existing books and shelves other than ones created by you (progress changes only on a book you added to a shelf yourself where possible).
- The `/api/` endpoints directly, except the setup calls of "Data for shelf journeys" (sign in, create one book, at most one shelf, add that book to a shelf); the `/ofrep/v1/` flag proxy, and the CSV export beyond one download check.

## Conventions

- Run every journey of every feature while you have budget left; do not stop after the first passing one. Skip only what a journey says to skip, and report each skipped journey with the reason.
- Data for shelf journeys: the UI can add a book (Add a book) and create a shelf (My shelves > New shelf), but it has **no way to put a book on a shelf** (the add-book form has no shelf field, the book page and search results have no "add to shelf" action; "Move to shelf" only moves a book already on a shelf). So before the shelf journeys (progress, move, export) and Home journey 2, set the data up **through the API** as the verify user, then do the journeys themselves in the browser with that session:
  1. Sign in with `curl`: `POST /api/auth/login` with JSON `{"username": "$GOODREADS_USER", "password": "$GOODREADS_PASSWORD"}`. The response has `token` and `user.id`. Take the credentials from the environment; never print them or the token in reports.
  2. Create a book: `POST /api/books` with header `Authorization: Bearer <token>` and JSON `{"title": "verify-<date> book", "author": "verify", "page_count": 100}`; note the returned book `id`.
  3. Get a shelf of the verify user: `GET /api/users/<user.id>/shelves`; if there is none, `POST /api/shelves` with `{"user_id": <user.id>, "name": "verify-<date>"}` (at most one new shelf per run).
  4. Put the book on it: `POST /api/shelves/<shelf id>/books` with `{"book_id": <book id>}`.
  5. In the browser use that same session: open `/`, set `localStorage` key `gr_token` to the token and reload; the app shows the **Sign out** button. Signing in through the API and reusing the session in the browser counts as covering `features/login.md` journey 2 step 3. If your browser tool cannot set it, sign in on the page instead.
  6. Walk the shelf journeys and Home journey 2 in the browser; the book is on My shelves.

  If the API setup fails or the credential is unavailable, use a book the verify user already has on a shelf; if there is none, report those journeys as skipped for lack of data instead of failing them. Never on production. Books and shelves cannot be deleted from the UI.
- One file per feature in `features/`; each journey has numbered steps and an "Expect" line with checkable results.
- Labels are quoted exactly as the page shows them. Loading states read "Loading <thing>…"; failures show a red alert "Could not load <thing>: …".
- Navigation is in-page (no URL changes): the address stays `/` for every page.
- Sections can be empty on a fresh target; the empty text is given in the journey.
- A footer "Version <x>" appears only when the `version-footer` feature flag is on; its absence is not a bug.

## Features

- `features/home.md`: Home dashboard
- `features/search.md`: Search
- `features/book-detail.md`: Book detail
- `features/shelves.md`: My shelves, progress, export
- `features/reviews.md`: Reviews
- `features/challenge.md`: Reading challenge
- `features/discover.md`: Discover and tags
- `features/add-book.md`: Add a book
- `features/login.md`: Login and register (only with the `login` flag on)

## Not covered

What not to check (staging may lack the catalog data; check only if the target visibly has it):

- Tag browsing (clicking a tag chip on Discover or a book page, the **Books tagged “<tag>”** page).
- **Similar books** on the book page.
- The "Load more" button.

- The mobile app (`GoodreadsCloneMobile`, Tauri) and the Go library `GoodreadsGoLib` (ratings): not user-facing web features of the deployed target.
- Creating, editing or deleting users, and editing or deleting books, shelves or tags: the API supports it but the UI has no screen for it.
- The `version-footer` flag toggle and the feature-flag endpoints.
