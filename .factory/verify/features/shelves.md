# My shelves

Why it matters: the core of the app: organising books and tracking reading progress per user.

## Journey 1: browse shelves [read-only]

1. Select the verify user, click **My shelves**.
2. Expect heading **My shelves**, an "Export as CSV" link, a tab list "Shelves" with one tab per shelf name (selected tab marked), and a grid of the selected shelf's books, each with a progress bar, "N% read", a "Pages read" or "Percent read" field, "Save progress", "Mark as finished", and "Move to shelf" (when another shelf exists). An empty shelf says "This shelf has no books yet."
3. Click another tab; expect that shelf's books.
4. If the user has no shelves expect "No shelves yet. Create one below."

## Journey 2: create a shelf [writes]

1. On My shelves leave "New shelf" empty and click "Create shelf"; expect "Give the shelf a name."
2. Type `verify-<date>` and click "Create shelf".
3. Expect a new tab named `verify-<date>` and the field cleared; the new shelf shows "This shelf has no books yet."
Undo: no UI delete; create at most one per run.

## Journey 3: update progress [writes]

Needs a book on a shelf (use a book you moved there, or one with progress you will restore).
1. On a book card enter a number in "Pages read" (or "Percent read") and click "Save progress".
2. Expect "N% read" and the progress bar to update, and the field to clear.
3. Enter a value above the maximum or text; expect "Pages read must be a whole number from 0 to <pages>." (or "Percent read …0 to 100.").
4. Click "Mark as finished"; expect 100% read.
Undo: save the original value (note it first).

## Journey 4: move a book to another shelf [writes]

1. On a card choose another shelf in "Move to shelf".
2. Expect the card disappears from this shelf and appears under the other tab. If it is already there: "That book is already on this shelf."
Undo: move it back.

## Journey 5: export shelves [read-only]

1. Click "Export as CSV".
2. Expect a file `shelves-<userId>.csv` to download with a header row.
