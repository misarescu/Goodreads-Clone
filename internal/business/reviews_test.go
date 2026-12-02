package business_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goodreads-clone.com/internal/business"
	"goodreads-clone.com/internal/db"
	"goodreads-clone.com/internal/mocks"
	"goodreads-clone.com/internal/storage"
)

type reviewMocks struct {
	books   *mocks.MockBookRepository
	users   *mocks.MockUserRepository
	reviews *mocks.MockReviewRepository
}

func newReviewBusiness(t *testing.T) (*business.Business, reviewMocks) {
	books := mocks.NewMockBookRepository(t)
	users := mocks.NewMockUserRepository(t)
	reviews := mocks.NewMockReviewRepository(t)
	store := &storage.Storage{Books: books, Users: users, Reviews: reviews}
	return &business.Business{Storage: store}, reviewMocks{books, users, reviews}
}

func TestBusiness_SaveReview_Validation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		rating int64
		body   string
		want   error
	}{
		{"rating 0", 0, "x", business.ErrInvalidRating},
		{"rating 6", 6, "x", business.ErrInvalidRating},
		{"empty body", 3, "", business.ErrInvalidBody},
		{"blank body", 3, "  \n", business.ErrInvalidBody},
		{"long body", 3, strings.Repeat("a", 5001), business.ErrInvalidBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, _ := newReviewBusiness(t)
			_, _, err := b.SaveReview(context.Background(), 1, 1, tt.rating, tt.body)
			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestBusiness_SaveReview(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	saved := &db.Review{ID: 1, BookID: 1, UserID: 2, Rating: 4, Body: "ok"}

	t.Run("creates", func(t *testing.T) {
		b, m := newReviewBusiness(t)
		books, users, reviews := m.books, m.users, m.reviews
		books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
		users.EXPECT().GetByID(ctx, int64(2)).Return(&db.User{ID: 2}, nil)
		reviews.EXPECT().Get(ctx, int64(1), int64(2)).Return(nil, sql.ErrNoRows)
		reviews.EXPECT().Upsert(ctx, int64(1), int64(2), int64(4), "ok").Return(saved, nil)
		rev, created, err := b.SaveReview(ctx, 1, 2, 4, "ok")
		require.NoError(t, err)
		assert.True(t, created)
		assert.Equal(t, saved, rev)
	})

	t.Run("replaces", func(t *testing.T) {
		b, m := newReviewBusiness(t)
		books, users, reviews := m.books, m.users, m.reviews
		books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
		users.EXPECT().GetByID(ctx, int64(2)).Return(&db.User{ID: 2}, nil)
		reviews.EXPECT().Get(ctx, int64(1), int64(2)).Return(saved, nil)
		reviews.EXPECT().Upsert(ctx, int64(1), int64(2), int64(4), "ok").Return(saved, nil)
		_, created, err := b.SaveReview(ctx, 1, 2, 4, "ok")
		require.NoError(t, err)
		assert.False(t, created)
	})

	t.Run("unknown book", func(t *testing.T) {
		b, m := newReviewBusiness(t)
		books := m.books
		books.EXPECT().GetByID(ctx, int64(1)).Return(nil, sql.ErrNoRows)
		_, _, err := b.SaveReview(ctx, 1, 2, 4, "ok")
		assert.ErrorIs(t, err, sql.ErrNoRows)
	})

	t.Run("unknown user", func(t *testing.T) {
		b, m := newReviewBusiness(t)
		books, users := m.books, m.users
		books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
		users.EXPECT().GetByID(ctx, int64(2)).Return(nil, sql.ErrNoRows)
		_, _, err := b.SaveReview(ctx, 1, 2, 4, "ok")
		assert.ErrorIs(t, err, sql.ErrNoRows)
	})

	t.Run("lookup failure", func(t *testing.T) {
		b, m := newReviewBusiness(t)
		books, users, reviews := m.books, m.users, m.reviews
		boom := errors.New("boom")
		books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
		users.EXPECT().GetByID(ctx, int64(2)).Return(&db.User{ID: 2}, nil)
		reviews.EXPECT().Get(ctx, int64(1), int64(2)).Return(nil, boom)
		_, _, err := b.SaveReview(ctx, 1, 2, 4, "ok")
		assert.ErrorIs(t, err, boom)
	})
}

func TestBusiness_ListAndDeleteReviews(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	b, m := newReviewBusiness(t)
	books, reviews := m.books, m.reviews
	books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
	rows0 := []db.ListReviewsByBookRow{{ID: 1, Username: "u"}}
	reviews.EXPECT().ListByBook(ctx, int64(1), int64(3), "rating", int64(20), int64(0)).Return(rows0, nil)
	rows, err := b.ListReviews(ctx, 1, 3, business.SortRating, 20, 0)
	require.NoError(t, err)
	assert.Len(t, rows, 1)

	b, m = newReviewBusiness(t)
	books = m.books
	books.EXPECT().GetByID(ctx, int64(9)).Return(nil, sql.ErrNoRows)
	_, err = b.ListReviews(ctx, 9, 0, business.SortRecent, 20, 0)
	require.ErrorIs(t, err, sql.ErrNoRows)

	b, _ = newReviewBusiness(t)
	_, err = b.ListReviews(ctx, 1, 0, "best", 20, 0)
	require.ErrorIs(t, err, business.ErrInvalidSort)
	for _, bad := range []int64{-1, 6} {
		_, err = b.ListReviews(ctx, 1, bad, business.SortRecent, 20, 0)
		require.ErrorIs(t, err, business.ErrInvalidMinRating)
	}

	b, m = newReviewBusiness(t)
	reviews = m.reviews
	reviews.EXPECT().Delete(ctx, int64(1), int64(2)).Return(sql.ErrNoRows)
	assert.ErrorIs(t, b.DeleteReview(ctx, 1, 2), sql.ErrNoRows)
}

func TestBusiness_WithReviewStats(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, m := newReviewBusiness(t)
	reviews := m.reviews
	m.books.EXPECT().TagsFor(ctx, []int64{1, 2}).Return(map[int64][]string{2: {"a", "b"}}, nil)
	reviews.EXPECT().Stats(ctx, []int64{1, 2}).Return([]db.GetReviewStatsRow{
		{BookID: 2, ReviewCount: 3, AverageRating: 13.0 / 3},
	}, nil)

	got, err := b.WithReviewStats(ctx, []db.Book{{ID: 1}, {ID: 2}})
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Nil(t, got[0].AverageRating)
	assert.Zero(t, got[0].ReviewCount)
	require.NotNil(t, got[1].AverageRating)
	assert.InDelta(t, 4.3, *got[1].AverageRating, 1e-9)
	assert.Equal(t, int64(3), got[1].ReviewCount)
	assert.Equal(t, []string{}, got[0].Tags)
	assert.Equal(t, []string{"a", "b"}, got[1].Tags)
}

func TestBusiness_ListUserReviews(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	b, m := newReviewBusiness(t)
	m.users.EXPECT().GetByID(ctx, int64(1)).Return(&db.User{ID: 1}, nil)
	m.reviews.EXPECT().ListByUser(ctx, int64(1), int64(20), int64(5)).
		Return([]db.ListReviewsByUserRow{{ID: 1, BookTitle: "T"}}, nil)
	rows, err := b.ListUserReviews(ctx, 1, 20, 5)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "T", rows[0].BookTitle)

	b, m = newReviewBusiness(t)
	m.users.EXPECT().GetByID(ctx, int64(9)).Return(nil, sql.ErrNoRows)
	_, err = b.ListUserReviews(ctx, 9, 20, 0)
	require.ErrorIs(t, err, sql.ErrNoRows)

	b, m = newReviewBusiness(t)
	boom := errors.New("boom")
	m.users.EXPECT().GetByID(ctx, int64(1)).Return(&db.User{ID: 1}, nil)
	m.reviews.EXPECT().ListByUser(ctx, int64(1), int64(20), int64(0)).Return(nil, boom)
	_, err = b.ListUserReviews(ctx, 1, 20, 0)
	require.ErrorIs(t, err, boom)
}

func TestBusiness_RatingSpread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	b, m := newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
	m.reviews.EXPECT().RatingCounts(ctx, int64(1)).Return([]db.GetRatingCountsRow{
		{Rating: 4, ReviewCount: 2}, {Rating: 5, ReviewCount: 1},
	}, nil)
	got, err := b.RatingSpread(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, map[string]int64{"1": 0, "2": 0, "3": 0, "4": 2, "5": 1}, got.Stars)
	assert.Equal(t, int64(3), got.ReviewCount)
	require.NotNil(t, got.AverageRating)
	assert.InDelta(t, 4.3, *got.AverageRating, 1e-9)

	b, m = newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(2)).Return(&db.Book{ID: 2}, nil)
	m.reviews.EXPECT().RatingCounts(ctx, int64(2)).Return(nil, nil)
	got, err = b.RatingSpread(ctx, 2)
	require.NoError(t, err)
	assert.Len(t, got.Stars, 5)
	assert.Zero(t, got.ReviewCount)
	assert.Nil(t, got.AverageRating)

	b, m = newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(9)).Return(nil, sql.ErrNoRows)
	_, err = b.RatingSpread(ctx, 9)
	require.ErrorIs(t, err, sql.ErrNoRows)

	b, m = newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
	m.reviews.EXPECT().RatingCounts(ctx, int64(1)).Return(nil, errors.New("boom"))
	_, err = b.RatingSpread(ctx, 1)
	require.Error(t, err)
}

func TestBusiness_WithReviewStats_IsNew(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	tests := []struct {
		name    string
		created time.Time
		want    bool
	}{
		{"29 days ago", now.Add(-29 * day), true},
		{"31 days ago", now.Add(-31 * day), false},
		{"exactly 30 days ago", now.Add(-30 * day), true},
		{"30 days and a second ago", now.Add(-30*day - time.Second), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, m := newReviewBusiness(t)
			b.Now = func() time.Time { return now }
			m.books.EXPECT().TagsFor(ctx, []int64{1}).Return(nil, nil)
			m.reviews.EXPECT().Stats(ctx, []int64{1}).Return(nil, nil)
			got, err := b.WithReviewStats(ctx, []db.Book{{ID: 1, CreatedAt: tt.created}})
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tt.want, got[0].IsNew)
		})
	}
}

func TestBusiness_GetBookDetail_RatingHistogram(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	b, m := newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(1)).Return(&db.Book{ID: 1}, nil)
	m.reviews.EXPECT().Stats(ctx, []int64{1}).Return(nil, nil)
	m.books.EXPECT().TagsFor(ctx, []int64{1}).Return(nil, nil)
	m.reviews.EXPECT().Ratings(ctx, int64(1)).Return([]int64{5, 4, 5, 1}, nil)
	got, err := b.GetBookDetail(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, [5]int{1, 0, 0, 1, 2}, got.RatingHistogram)

	// No ratings: five zeros.
	b, m = newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(2)).Return(&db.Book{ID: 2}, nil)
	m.reviews.EXPECT().Stats(ctx, []int64{2}).Return(nil, nil)
	m.books.EXPECT().TagsFor(ctx, []int64{2}).Return(nil, nil)
	m.reviews.EXPECT().Ratings(ctx, int64(2)).Return(nil, nil)
	got, err = b.GetBookDetail(ctx, 2)
	require.NoError(t, err)
	assert.Equal(t, [5]int{}, got.RatingHistogram)

	// Out-of-range rating: Histogram error is returned.
	b, m = newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(3)).Return(&db.Book{ID: 3}, nil)
	m.reviews.EXPECT().Stats(ctx, []int64{3}).Return(nil, nil)
	m.books.EXPECT().TagsFor(ctx, []int64{3}).Return(nil, nil)
	m.reviews.EXPECT().Ratings(ctx, int64(3)).Return([]int64{6}, nil)
	_, err = b.GetBookDetail(ctx, 3)
	require.Error(t, err)

	// Storage error.
	b, m = newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(4)).Return(&db.Book{ID: 4}, nil)
	m.reviews.EXPECT().Stats(ctx, []int64{4}).Return(nil, nil)
	m.books.EXPECT().TagsFor(ctx, []int64{4}).Return(nil, nil)
	m.reviews.EXPECT().Ratings(ctx, int64(4)).Return(nil, errors.New("boom"))
	_, err = b.GetBookDetail(ctx, 4)
	require.Error(t, err)

	// Missing book.
	b, m = newReviewBusiness(t)
	m.books.EXPECT().GetByID(ctx, int64(9)).Return(nil, sql.ErrNoRows)
	_, err = b.GetBookDetail(ctx, 9)
	require.ErrorIs(t, err, sql.ErrNoRows)
}
