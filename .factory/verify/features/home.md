# Home

Why it matters: the landing page; it proves the app, API and user list work, and summarises the user's reading.

## Journey 1: the app loads and shows the user's dashboard [read-only]

1. Open `/`.
2. Expect the top bar: brand "Goodreads", a search box (placeholder "Search title or author…"), a **User** drop-down, and nav buttons Home, My shelves, Reviews, Challenge, Discover, Add a book. "Home" is the current page.
3. Select the verify user in **User** (see README).
4. Expect heading **Home** with three sections: **Currently reading**, **Reading challenge**, **You might like**. No red "Could not load …" alerts.
5. Expect Currently reading to show book cards with a progress bar and "N% read", or "You are not reading anything right now."
6. Expect Reading challenge to show "X of Y books read in <year>" with a ring, or "No <year> reading challenge yet. Set a goal on the Challenge page."
7. Expect You might like to show up to 4 book cards (with "Because readers who finished … also finished this" when available) or "No recommendations yet. Finish some books to get suggestions."

## Journey 2: open a book from Home [read-only]

1. On Home click a book title in a card (if any).
2. Expect the Book detail page (see book-detail.md) with a "← Back" button.
3. Click "← Back"; expect Home again.
