# Verify feature map: Goodreads Clone

## What the application is

A book-tracking web app (Goodreads-style): browse and search a book catalog, keep books on shelves with reading progress, write reviews, set a yearly reading challenge, and discover books by tag and recommendation. One single-page app (React) served by a Go backend; the page title area shows the brand "Goodreads".

## How to reach it

- Target `staging` (stage `staging` in `.factory/config.yaml`): `http://goodreads-stg.stages.svc.cluster.local`, reachable from the factory network only. Open `/` in a browser.
- Production (`http://goodreads.stages.svc.cluster.local`) is not a Verify target; treat it as production if you are pointed at it (read-only journeys only, see below).
- `/api/version` returns the running version as JSON; `/api/health` and `/api/ready` report health.

## How to sign in

When the `login` feature flag is off there is **no sign-in**; when it is on, see `features/login.md` (sign in or register, then a **Sign out** button replaces the **User** drop-down). In the flag-off mode the app has no login page, password or session. The top bar has a **User** drop-down (labelled "User") listing every user by username; the first user is selected on load. Everything the app shows (shelves, reviews, challenge, recommendations) is for the selected user. "Signing in" means: open `/` and see the top bar with the "Goodreads" brand, the "Search books" box, the **User** drop-down and the navigation **Main** (Home, My shelves, Reviews, Challenge, Discover, Add a book).

Credential: `$GOODREADS_USER` (the verify credential of the project's settings) is the username of the verification user. Where a journey says "select the verify user", choose the option in the **User** drop-down whose text equals `$GOODREADS_USER`. If the variable is unset or no such option exists, use the first user and say so in your report. No password exists or is needed. Do not guess other variables.

With the `login` flag on there is no **User** drop-down and no `$GOODREADS_USER` to select: the app shows the **Sign in** page first and every `/api/` call needs the bearer token the app gets at sign-in (a request without a valid token is answered 401, which sends you back to **Sign in**). No sign-in credential variable is documented for that mode, so register a throwaway user named `verify-<date>-<random>` (see `features/login.md`, journey 1) and sign in with it. Registered users cannot be deleted from the UI; register at most one per run, and not on production. A target's mode shows on its first page: the **Sign in** heading (flag on) or the top bar with the **User** drop-down (flag off).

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

- Other users' data: do not post reviews or change shelves while another user than the verify user is selected.
- Existing books and shelves other than ones created by you (progress changes only on a book you added to a shelf yourself where possible).
- The `/api/` endpoints directly, the `/ofrep/v1/` flag proxy, and the CSV export beyond one download check.

## Conventions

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

- The mobile app (`GoodreadsCloneMobile`, Tauri) and the Go library `GoodreadsGoLib` (ratings): not user-facing web features of the deployed target.
- Creating, editing or deleting users, and editing or deleting books, shelves or tags: the API supports it but the UI has no screen for it.
- The `version-footer` flag toggle and the feature-flag endpoints.
