package business

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/misarescu/GoodreadsGoLib/ratings"

	"goodreads-clone.com/internal/db"
)

// Review bounds.
const (
	MinRating     = 1
	MaxRating     = 5
	MaxReviewBody = 5000
)

// Review list orders.
const (
	SortRecent = "recent"
	SortRating = "rating"
)

// Review validation errors.
var (
	ErrInvalidRating    = errors.New("rating must be between 1 and 5")
	ErrInvalidBody      = errors.New("body must be between 1 and 5000 characters")
	ErrInvalidSort      = errors.New("sort must be recent or rating")
	ErrInvalidMinRating = errors.New("min_rating must be an integer from 1 to 5")
)

// BookWithStats is a book with its review statistics.
type BookWithStats struct {
	db.Book

	Tags          []string `json:"tags"`
	AverageRating *float64 `json:"average_rating"`
	ReviewCount   int64    `json:"review_count"`
	IsNew         bool     `json:"is_new"`
}

// NewBookWindow is how long after being added a book counts as new.
const NewBookWindow = 30 * 24 * time.Hour

// isNew reports whether a book created at createdAt was added within NewBookWindow
// of now. A book added exactly NewBookWindow ago is still new.
func isNew(createdAt, now time.Time) bool {
	return !createdAt.Before(now.Add(-NewBookWindow))
}

// SaveReview creates the user's review of a book or replaces the existing one.
// created reports whether a new review was made. It returns an error wrapping
// sql.ErrNoRows when the book or the user does not exist.
func (b *Business) SaveReview(
	ctx context.Context, bookID, userID, rating int64, body string,
) (rev *db.Review, created bool, err error) {
	if rating < MinRating || rating > MaxRating {
		return nil, false, ErrInvalidRating
	}
	if strings.TrimSpace(body) == "" || utf8.RuneCountInString(body) > MaxReviewBody {
		return nil, false, ErrInvalidBody
	}
	if _, err := b.Storage.Books.GetByID(ctx, bookID); err != nil {
		return nil, false, fmt.Errorf("failed to get book for review: %w", err)
	}
	if _, err := b.Storage.Users.GetByID(ctx, userID); err != nil {
		return nil, false, fmt.Errorf("failed to get user for review: %w", err)
	}
	_, err = b.Storage.Reviews.Get(ctx, bookID, userID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		created = true
	case err != nil:
		return nil, false, fmt.Errorf("failed to look up review: %w", err)
	}
	rev, err = b.Storage.Reviews.Upsert(ctx, bookID, userID, rating, body)
	if err != nil {
		return nil, false, fmt.Errorf("failed to save review: %w", err)
	}
	return rev, created, nil
}

// ListReviews returns a book's reviews ordered by sort (SortRecent or SortRating)
// and rated at least minRating (0 means any). It returns ErrInvalidSort or
// ErrInvalidMinRating for bad options, and an error wrapping sql.ErrNoRows
// when the book does not exist.
func (b *Business) ListReviews(
	ctx context.Context, bookID, minRating int64, sort string, limit, offset int64,
) ([]db.ListReviewsByBookRow, error) {
	if sort != SortRecent && sort != SortRating {
		return nil, ErrInvalidSort
	}
	if minRating != 0 && (minRating < MinRating || minRating > MaxRating) {
		return nil, ErrInvalidMinRating
	}
	if _, err := b.Storage.Books.GetByID(ctx, bookID); err != nil {
		return nil, fmt.Errorf("failed to get book for reviews: %w", err)
	}
	rows, err := b.Storage.Reviews.ListByBook(ctx, bookID, minRating, sort, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list reviews: %w", err)
	}
	return rows, nil
}

// DeleteReview removes a user's review of a book. It returns an error
// wrapping sql.ErrNoRows when there is no such review.
func (b *Business) DeleteReview(ctx context.Context, bookID, userID int64) error {
	if err := b.Storage.Reviews.Delete(ctx, bookID, userID); err != nil {
		return fmt.Errorf("failed to delete review: %w", err)
	}
	return nil
}

// WithReviewStats attaches the average rating (one decimal, nil without
// reviews) and review count to each book.
func (b *Business) WithReviewStats(ctx context.Context, books []db.Book) ([]BookWithStats, error) {
	ids := make([]int64, len(books))
	for i, bk := range books {
		ids[i] = bk.ID
	}
	stats, err := b.Storage.Reviews.Stats(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to get review stats: %w", err)
	}
	tags, err := b.tagsByBook(ctx, books)
	if err != nil {
		return nil, err
	}
	byBook := make(map[int64]db.GetReviewStatsRow, len(stats))
	for _, s := range stats {
		byBook[s.BookID] = s
	}
	now := b.now()
	out := make([]BookWithStats, len(books))
	for i, bk := range books {
		out[i] = BookWithStats{Book: bk, Tags: orEmpty(tags[bk.ID]), IsNew: isNew(bk.CreatedAt, now)}
		if s, ok := byBook[bk.ID]; ok && s.ReviewCount > 0 {
			avg := math.Round(s.AverageRating*10) / 10
			out[i].AverageRating = &avg
			out[i].ReviewCount = s.ReviewCount
		}
	}
	return out, nil
}

// WithReviewStat is WithReviewStats for a single book.
func (b *Business) WithReviewStat(ctx context.Context, book *db.Book) (*BookWithStats, error) {
	out, err := b.WithReviewStats(ctx, []db.Book{*book})
	if err != nil {
		return nil, err
	}
	return &out[0], nil
}

// BookDetail is a book with its review statistics and rating histogram.
type BookDetail struct {
	BookWithStats

	// RatingHistogram counts the book's ratings per star; index 0 is 1 star.
	RatingHistogram [5]int `json:"rating_histogram"`
}

// GetBookDetail returns a book with its review statistics and rating histogram.
// It returns an error wrapping sql.ErrNoRows when the book does not exist.
func (b *Business) GetBookDetail(ctx context.Context, id int64) (*BookDetail, error) {
	book, err := b.GetBookByID(ctx, id)
	if err != nil {
		return nil, err
	}
	withStats, err := b.WithReviewStat(ctx, book)
	if err != nil {
		return nil, err
	}
	rows, err := b.Storage.Reviews.Ratings(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to list ratings: %w", err)
	}
	stars := make([]int, len(rows))
	for i, r := range rows {
		stars[i] = int(r)
	}
	hist, err := ratings.Histogram(stars)
	if err != nil {
		return nil, fmt.Errorf("failed to compute rating histogram: %w", err)
	}
	return &BookDetail{BookWithStats: *withStats, RatingHistogram: hist}, nil
}

// ListUserReviews returns the reviews a user wrote, newest first, each with
// the reviewed book's title. It returns an error wrapping sql.ErrNoRows when
// the user does not exist.
func (b *Business) ListUserReviews(
	ctx context.Context, userID, limit, offset int64,
) ([]db.ListReviewsByUserRow, error) {
	if _, err := b.Storage.Users.GetByID(ctx, userID); err != nil {
		return nil, fmt.Errorf("failed to get user for reviews: %w", err)
	}
	rows, err := b.Storage.Reviews.ListByUser(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list user reviews: %w", err)
	}
	return rows, nil
}

// RatingSpread is how a book's reviews are spread across the ratings.
type RatingSpread struct {
	BookID        int64            `json:"book_id"`
	ReviewCount   int64            `json:"review_count"`
	AverageRating *float64         `json:"average_rating"`
	Stars         map[string]int64 `json:"stars"`
}

// RatingSpread counts a book's reviews per rating. Stars always has the keys
// "1" to "5"; the average is rounded like BookWithStats and nil without
// reviews. It returns an error wrapping sql.ErrNoRows when the book does not
// exist.
func (b *Business) RatingSpread(ctx context.Context, bookID int64) (*RatingSpread, error) {
	if _, err := b.Storage.Books.GetByID(ctx, bookID); err != nil {
		return nil, fmt.Errorf("failed to get book for rating spread: %w", err)
	}
	rows, err := b.Storage.Reviews.RatingCounts(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to count ratings: %w", err)
	}
	spread := &RatingSpread{BookID: bookID, Stars: make(map[string]int64, MaxRating)}
	for star := MinRating; star <= MaxRating; star++ {
		spread.Stars[strconv.Itoa(star)] = 0
	}
	var sum int64
	for _, r := range rows {
		if r.Rating < MinRating || r.Rating > MaxRating {
			continue
		}
		spread.Stars[strconv.FormatInt(r.Rating, 10)] = r.ReviewCount
		spread.ReviewCount += r.ReviewCount
		sum += r.Rating * r.ReviewCount
	}
	if spread.ReviewCount > 0 {
		avg := math.Round(float64(sum)/float64(spread.ReviewCount)*10) / 10
		spread.AverageRating = &avg
	}
	return spread, nil
}
