# Add a book

Why it matters: the only way to put new books in the catalog from the UI.

## Journey 1: add a book [writes]

1. Click **Add a book**; expect heading **Add a book** and the form fields Title, Author, Page count, ISBN, Release date, Language, Cover URL, and an "Add book" button.
2. Click "Add book" empty; expect "Title is required." and "Author is required."
3. Enter Title `verify-<date> book`, Author `Verify Bot`, Page count `abc`; expect "Page count must be a whole number." (the field is numeric, so the browser may refuse text; use `0` or `-1` instead).
4. Set Page count `100`, leave the rest empty, click "Add book".
5. Expect a status "Added verify-<date> book" and the form cleared.
6. Search for `verify-<date>`; expect the book among the results.
7. Entering an ISBN that already exists should show an error alert from the server instead of the success message.
Undo: no UI delete; add at most one or two books per run and report their titles.
