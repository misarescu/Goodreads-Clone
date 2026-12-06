-- name: AddBookToShelf :one
INSERT INTO shelf_books (shelf_id, book_id, pages_read, progress_percent)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetShelfBook :one
SELECT * FROM shelf_books WHERE shelf_id = ? AND book_id = ?;

-- name: UpdateShelfBookProgress :one
UPDATE shelf_books SET
    pages_read = sqlc.arg(pages_read),
    progress_percent = sqlc.arg(progress_percent),
    finished_at = CASE
        WHEN sqlc.arg(progress_percent) >= 100 THEN COALESCE(finished_at, CURRENT_TIMESTAMP)
        ELSE NULL
    END,
    updated_at = CURRENT_TIMESTAMP
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: RemoveBookFromShelf :exec
DELETE FROM shelf_books WHERE shelf_id = ? AND book_id = ?;

-- name: ListBooksOnShelf :many
SELECT sb.*, b.title, b.author, b.page_count
FROM shelf_books sb
JOIN books b ON sb.book_id = b.id
WHERE sb.shelf_id = ?
ORDER BY sb.added_at DESC, sb.id DESC
LIMIT ? OFFSET ?;

-- name: CountBooksOnShelf :one
SELECT COUNT(*) FROM shelf_books WHERE shelf_id = ?;

-- name: GetUserBookShelves :many
SELECT s.* FROM shelves s
JOIN shelf_books sb ON s.id = sb.shelf_id
WHERE s.user_id = ? AND sb.book_id = ?;

-- name: GetUserReadingStats :one
SELECT
    COUNT(*) AS books_on_shelves,
    CAST(COALESCE(SUM(per_book.pages_read), 0) AS INTEGER) AS pages_read,
    CAST(COALESCE(SUM(CASE WHEN per_book.progress_percent = 100 THEN 1 ELSE 0 END), 0) AS INTEGER) AS books_finished
FROM (
    SELECT
        sb.book_id,
        MAX(sb.pages_read) AS pages_read,
        MAX(sb.progress_percent) AS progress_percent
    FROM shelf_books sb
    JOIN shelves s ON s.id = sb.shelf_id
    WHERE s.user_id = ?
    GROUP BY sb.book_id
) AS per_book;

-- name: MoveShelfBook :execrows
UPDATE shelf_books SET
    shelf_id = sqlc.arg(to_shelf_id),
    updated_at = CURRENT_TIMESTAMP
WHERE shelf_id = sqlc.arg(from_shelf_id) AND book_id = sqlc.arg(book_id);

-- name: GetBookOnShelf :one
SELECT sb.*, b.title, b.author, b.page_count
FROM shelf_books sb
JOIN books b ON sb.book_id = b.id
WHERE sb.shelf_id = ? AND sb.book_id = ?;

-- name: ListUserShelfBooksForExport :many
SELECT
    s.name AS shelf,
    b.title,
    b.author,
    b.isbn,
    sb.pages_read,
    sb.progress_percent,
    CAST(COALESCE(CAST(sb.finished_at AS TEXT), '') AS TEXT) AS finished_at,
    sb.added_at
FROM shelf_books sb
JOIN shelves s ON s.id = sb.shelf_id
JOIN books b ON b.id = sb.book_id
WHERE s.user_id = ?
ORDER BY s.name, b.title, b.id;

-- name: ListMonthlyFinishedBooks :many
SELECT
    CAST(strftime('%m', first_finished) AS INTEGER) AS month,
    COUNT(*) AS books_finished,
    CAST(COALESCE(SUM(page_count), 0) AS INTEGER) AS pages_finished
FROM (
    SELECT MIN(sb.finished_at) AS first_finished, b.page_count AS page_count
    FROM shelf_books sb
    JOIN shelves s ON s.id = sb.shelf_id
    JOIN books b ON b.id = sb.book_id
    WHERE s.user_id = sqlc.arg(user_id)
      AND sb.finished_at IS NOT NULL
      AND CAST(strftime('%Y', sb.finished_at) AS INTEGER) = CAST(sqlc.arg(year) AS INTEGER)
    GROUP BY b.id
) AS per_book
GROUP BY month
ORDER BY month;
