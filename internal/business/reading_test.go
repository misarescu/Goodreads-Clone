package business_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"goodreads-clone.com/internal/business"
	"goodreads-clone.com/internal/db"
	"goodreads-clone.com/internal/mocks"
	"goodreads-clone.com/internal/storage"
)

func TestBusiness_AddBookToShelf(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shelfID := int64(1)
	bookID := int64(2)

	tests := []struct {
		name            string
		pagesRead       int64
		progressPercent int64
		mockSetup       func(*mocks.MockShelfBookRepository)
		wantErr         bool
		checkResult     func(*testing.T, *db.ShelfBook)
	}{
		{
			name:            "successful add without progress",
			pagesRead:       0,
			progressPercent: 0,
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					Add(ctx, shelfID, bookID, int64(0), int64(0)).
					Return(&db.ShelfBook{
						ID:              1,
						ShelfID:         shelfID,
						BookID:          bookID,
						PagesRead:       0,
						ProgressPercent: 0,
					}, nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, sb *db.ShelfBook) {
				assert.Equal(t, shelfID, sb.ShelfID)
				assert.Equal(t, bookID, sb.BookID)
				assert.Equal(t, int64(0), sb.PagesRead)
				assert.Equal(t, int64(0), sb.ProgressPercent)
			},
		},
		{
			name:            "successful add with progress",
			pagesRead:       150,
			progressPercent: 50,
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					Add(ctx, shelfID, bookID, int64(150), int64(50)).
					Return(&db.ShelfBook{
						ID:              1,
						ShelfID:         shelfID,
						BookID:          bookID,
						PagesRead:       150,
						ProgressPercent: 50,
					}, nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, sb *db.ShelfBook) {
				assert.Equal(t, int64(150), sb.PagesRead)
				assert.Equal(t, int64(50), sb.ProgressPercent)
			},
		},
		{
			name:            "duplicate shelf_book error",
			pagesRead:       0,
			progressPercent: 0,
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					Add(ctx, shelfID, bookID, mock.Anything, mock.Anything).
					Return(nil, errors.New("UNIQUE constraint failed")).
					Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockShelfBookRepo := mocks.NewMockShelfBookRepository(t)
			tt.mockSetup(mockShelfBookRepo)

			b := &business.Business{
				Storage: &storage.Storage{
					ShelfBooks: mockShelfBookRepo,
				},
			}

			shelfBook, err := b.AddBookToShelf(ctx, shelfID, bookID, tt.pagesRead, tt.progressPercent)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				tt.checkResult(t, shelfBook)
			}
		})
	}
}

func TestBusiness_GetShelfBook(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shelfID := int64(1)
	bookID := int64(2)

	tests := []struct {
		name        string
		mockSetup   func(*mocks.MockShelfBookRepository)
		wantErr     bool
		checkResult func(*testing.T, *db.ShelfBook)
	}{
		{
			name: "shelf_book found",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					Get(ctx, shelfID, bookID).
					Return(&db.ShelfBook{
						ID:              1,
						ShelfID:         shelfID,
						BookID:          bookID,
						PagesRead:       100,
						ProgressPercent: 25,
					}, nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, sb *db.ShelfBook) {
				assert.Equal(t, shelfID, sb.ShelfID)
				assert.Equal(t, bookID, sb.BookID)
				assert.Equal(t, int64(100), sb.PagesRead)
			},
		},
		{
			name: "shelf_book not found",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					Get(ctx, shelfID, bookID).
					Return(nil, sql.ErrNoRows).
					Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockShelfBookRepo := mocks.NewMockShelfBookRepository(t)
			tt.mockSetup(mockShelfBookRepo)

			b := &business.Business{
				Storage: &storage.Storage{
					ShelfBooks: mockShelfBookRepo,
				},
			}

			shelfBook, err := b.GetShelfBook(ctx, shelfID, bookID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				tt.checkResult(t, shelfBook)
			}
		})
	}
}

func TestBusiness_UpdateReadingProgress(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shelfBookID := int64(1)

	tests := []struct {
		name            string
		pagesRead       int64
		progressPercent int64
		mockSetup       func(*mocks.MockShelfBookRepository)
		wantErr         bool
		checkResult     func(*testing.T, *db.ShelfBook)
	}{
		{
			name:            "successful update",
			pagesRead:       200,
			progressPercent: 50,
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					UpdateProgress(ctx, shelfBookID, int64(200), int64(50)).
					Return(&db.ShelfBook{
						ID:              shelfBookID,
						PagesRead:       200,
						ProgressPercent: 50,
					}, nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, sb *db.ShelfBook) {
				assert.Equal(t, int64(200), sb.PagesRead)
				assert.Equal(t, int64(50), sb.ProgressPercent)
			},
		},
		{
			name:            "update to completion",
			pagesRead:       400,
			progressPercent: 100,
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					UpdateProgress(ctx, shelfBookID, int64(400), int64(100)).
					Return(&db.ShelfBook{
						ID:              shelfBookID,
						PagesRead:       400,
						ProgressPercent: 100,
					}, nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, sb *db.ShelfBook) {
				assert.Equal(t, int64(400), sb.PagesRead)
				assert.Equal(t, int64(100), sb.ProgressPercent)
			},
		},
		{
			name:            "shelf_book not found",
			pagesRead:       100,
			progressPercent: 50,
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					UpdateProgress(ctx, shelfBookID, mock.Anything, mock.Anything).
					Return(nil, sql.ErrNoRows).
					Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockShelfBookRepo := mocks.NewMockShelfBookRepository(t)
			tt.mockSetup(mockShelfBookRepo)

			b := &business.Business{
				Storage: &storage.Storage{
					ShelfBooks: mockShelfBookRepo,
				},
			}

			shelfBook, err := b.UpdateReadingProgress(ctx, shelfBookID, tt.pagesRead, tt.progressPercent)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				tt.checkResult(t, shelfBook)
			}
		})
	}
}

func TestBusiness_RemoveBookFromShelf(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shelfID := int64(1)
	bookID := int64(2)

	tests := []struct {
		name      string
		mockSetup func(*mocks.MockShelfBookRepository)
		wantErr   bool
	}{
		{
			name: "successful remove",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					Remove(ctx, shelfID, bookID).
					Return(nil).
					Once()
			},
			wantErr: false,
		},
		{
			name: "error propagated",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					Remove(ctx, shelfID, bookID).
					Return(errors.New("database error")).
					Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockShelfBookRepo := mocks.NewMockShelfBookRepository(t)
			tt.mockSetup(mockShelfBookRepo)

			b := &business.Business{
				Storage: &storage.Storage{
					ShelfBooks: mockShelfBookRepo,
				},
			}

			err := b.RemoveBookFromShelf(ctx, shelfID, bookID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBusiness_ListBooksOnShelf(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	shelfID := int64(1)

	tests := []struct {
		name        string
		mockSetup   func(*mocks.MockShelfBookRepository)
		wantErr     bool
		checkResult func(*testing.T, []db.ListBooksOnShelfRow)
	}{
		{
			name: "books found",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					ListBooksOnShelf(ctx, shelfID, int64(20), int64(0)).
					Return([]db.ListBooksOnShelfRow{
						{BookID: 1, Title: "Book 1", Author: "Author 1", ShelfID: shelfID},
						{BookID: 2, Title: "Book 2", Author: "Author 2", ShelfID: shelfID},
					}, int64(7), nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, books []db.ListBooksOnShelfRow) {
				assert.Len(t, books, 2)
				assert.Equal(t, "Book 1", books[0].Title)
				assert.Equal(t, "Book 2", books[1].Title)
			},
		},
		{
			name: "empty shelf",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					ListBooksOnShelf(ctx, shelfID, int64(20), int64(0)).
					Return([]db.ListBooksOnShelfRow{}, int64(0), nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, books []db.ListBooksOnShelfRow) {
				assert.Empty(t, books)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockShelfBookRepo := mocks.NewMockShelfBookRepository(t)
			tt.mockSetup(mockShelfBookRepo)

			b := &business.Business{
				Storage: &storage.Storage{
					ShelfBooks: mockShelfBookRepo,
				},
			}

			books, _, err := b.ListBooksOnShelf(ctx, shelfID, 20, 0)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				tt.checkResult(t, books)
			}
		})
	}
}

func TestBusiness_GetUserBookShelves(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	userID := int64(1)
	bookID := int64(2)

	tests := []struct {
		name        string
		mockSetup   func(*mocks.MockShelfBookRepository)
		wantErr     bool
		checkResult func(*testing.T, []db.Shelf)
	}{
		{
			name: "book on multiple shelves",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					GetUserBookShelves(ctx, userID, bookID).
					Return([]db.Shelf{
						{ID: 1, UserID: userID, Name: "To Read"},
						{ID: 2, UserID: userID, Name: "Favorites"},
					}, nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, shelves []db.Shelf) {
				assert.Len(t, shelves, 2)
				assert.Equal(t, "To Read", shelves[0].Name)
				assert.Equal(t, "Favorites", shelves[1].Name)
			},
		},
		{
			name: "book not on any shelves",
			mockSetup: func(m *mocks.MockShelfBookRepository) {
				m.EXPECT().
					GetUserBookShelves(ctx, userID, bookID).
					Return([]db.Shelf{}, nil).
					Once()
			},
			wantErr: false,
			checkResult: func(t *testing.T, shelves []db.Shelf) {
				assert.Empty(t, shelves)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockShelfBookRepo := mocks.NewMockShelfBookRepository(t)
			tt.mockSetup(mockShelfBookRepo)

			b := &business.Business{
				Storage: &storage.Storage{
					ShelfBooks: mockShelfBookRepo,
				},
			}

			shelves, err := b.GetUserBookShelves(ctx, userID, bookID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				tt.checkResult(t, shelves)
			}
		})
	}
}

func TestBusiness_GetUserReadingStats(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	userID := int64(7)

	t.Run("returns stats", func(t *testing.T) {
		t.Parallel()
		users := mocks.NewMockUserRepository(t)
		sbs := mocks.NewMockShelfBookRepository(t)
		users.EXPECT().GetByID(ctx, userID).Return(&db.User{ID: userID}, nil).Once()
		sbs.EXPECT().GetUserReadingStats(ctx, userID).
			Return(&db.GetUserReadingStatsRow{BooksOnShelves: 3, PagesRead: 450, BooksFinished: 1}, nil).Once()
		b := &business.Business{Storage: &storage.Storage{Users: users, ShelfBooks: sbs}}

		got, err := b.GetUserReadingStats(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, int64(3), got.BooksOnShelves)
		assert.Equal(t, int64(450), got.PagesRead)
		assert.Equal(t, int64(1), got.BooksFinished)
	})

	t.Run("unknown user", func(t *testing.T) {
		t.Parallel()
		users := mocks.NewMockUserRepository(t)
		sbs := mocks.NewMockShelfBookRepository(t)
		users.EXPECT().GetByID(ctx, userID).Return(nil, sql.ErrNoRows).Once()
		b := &business.Business{Storage: &storage.Storage{Users: users, ShelfBooks: sbs}}

		got, err := b.GetUserReadingStats(ctx, userID)
		require.ErrorIs(t, err, sql.ErrNoRows)
		assert.Nil(t, got)
	})

	t.Run("stats error", func(t *testing.T) {
		t.Parallel()
		users := mocks.NewMockUserRepository(t)
		sbs := mocks.NewMockShelfBookRepository(t)
		users.EXPECT().GetByID(ctx, userID).Return(&db.User{ID: userID}, nil).Once()
		sbs.EXPECT().GetUserReadingStats(ctx, userID).Return(nil, errors.New("boom")).Once()
		b := &business.Business{Storage: &storage.Storage{Users: users, ShelfBooks: sbs}}

		_, err := b.GetUserReadingStats(ctx, userID)
		require.Error(t, err)
	})
}

func TestBusiness_RecordReadingProgress(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	i := func(v int64) *int64 { return &v }
	paged := sql.NullInt64{Int64: 300, Valid: true}

	tests := []struct {
		name        string
		pageCount   sql.NullInt64
		pages, pct  *int64
		wantPages   int64
		wantPercent int64
		wantInvalid bool
	}{
		{name: "rounds down", pageCount: paged, pages: i(100), wantPages: 100, wantPercent: 33},
		{name: "complete", pageCount: paged, pages: i(300), wantPages: 300, wantPercent: 100},
		{name: "above page count", pageCount: paged, pages: i(301), wantInvalid: true},
		{name: "missing pages", pageCount: paged, wantInvalid: true},
		{name: "percent without page count", pct: i(40), wantPages: 7, wantPercent: 40},
		{name: "percent out of range", pct: i(101), wantInvalid: true},
		{name: "pages without page count", pages: i(5), wantInvalid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sbRepo := mocks.NewMockShelfBookRepository(t)
			bookRepo := mocks.NewMockBookRepository(t)
			sbRepo.EXPECT().Get(ctx, int64(1), int64(2)).
				Return(&db.ShelfBook{ID: 9, PagesRead: 7}, nil).Once()
			bookRepo.EXPECT().GetByID(ctx, int64(2)).Return(&db.Book{ID: 2, PageCount: tt.pageCount}, nil).Once()
			if !tt.wantInvalid {
				sbRepo.EXPECT().UpdateProgress(ctx, int64(9), tt.wantPages, tt.wantPercent).
					Return(&db.ShelfBook{ID: 9}, nil).Once()
			}
			b := &business.Business{Storage: &storage.Storage{ShelfBooks: sbRepo, Books: bookRepo}}

			_, err := b.RecordReadingProgress(ctx, 1, 2, tt.pages, tt.pct)
			if tt.wantInvalid {
				require.ErrorIs(t, err, business.ErrInvalidProgress)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestBusiness_GetMonthlyReadingStats(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	userID := int64(7)
	clock := func() time.Time { return time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC) }
	newBiz := func(t *testing.T) (*business.Business, *mocks.MockUserRepository, *mocks.MockShelfBookRepository) {
		users := mocks.NewMockUserRepository(t)
		sbs := mocks.NewMockShelfBookRepository(t)
		return &business.Business{Storage: &storage.Storage{Users: users, ShelfBooks: sbs}, Now: clock}, users, sbs
	}
	ptr := func(v int64) *int64 { return &v }

	t.Run("fills twelve months", func(t *testing.T) {
		t.Parallel()
		b, users, sbs := newBiz(t)
		users.EXPECT().GetByID(ctx, userID).Return(&db.User{ID: userID}, nil).Once()
		sbs.EXPECT().ListMonthlyFinished(ctx, userID, int64(2025)).Return([]db.ListMonthlyFinishedBooksRow{
			{Month: 2, BooksFinished: 3, PagesFinished: 150},
			{Month: 12, BooksFinished: 1, PagesFinished: 0},
		}, nil).Once()

		got, err := b.GetMonthlyReadingStats(ctx, userID, ptr(2025))
		require.NoError(t, err)
		require.Len(t, got, 12)
		for i, m := range got {
			assert.Equal(t, i+1, m.Month)
		}
		assert.Equal(t, business.MonthlyReading{Month: 2, BooksFinished: 3, PagesFinished: 150}, got[1])
		assert.Equal(t, business.MonthlyReading{Month: 12, BooksFinished: 1}, got[11])
		assert.Equal(t, business.MonthlyReading{Month: 1}, got[0])
	})

	t.Run("defaults to the current year", func(t *testing.T) {
		t.Parallel()
		b, users, sbs := newBiz(t)
		users.EXPECT().GetByID(ctx, userID).Return(&db.User{ID: userID}, nil).Once()
		sbs.EXPECT().ListMonthlyFinished(ctx, userID, int64(2026)).Return(nil, nil).Once()

		got, err := b.GetMonthlyReadingStats(ctx, userID, nil)
		require.NoError(t, err)
		assert.Len(t, got, 12)
	})

	t.Run("year bounds", func(t *testing.T) {
		t.Parallel()
		for year, ok := range map[int64]bool{1899: false, 1900: true, 2027: true, 2028: false, -1: false} {
			b, users, sbs := newBiz(t)
			if ok {
				users.EXPECT().GetByID(ctx, userID).Return(&db.User{ID: userID}, nil).Once()
				sbs.EXPECT().ListMonthlyFinished(ctx, userID, year).Return(nil, nil).Once()
			}
			_, err := b.GetMonthlyReadingStats(ctx, userID, ptr(year))
			if ok {
				require.NoError(t, err, year)
			} else {
				require.ErrorIs(t, err, business.ErrInvalidYear, year)
			}
		}
	})

	t.Run("unknown user", func(t *testing.T) {
		t.Parallel()
		b, users, _ := newBiz(t)
		users.EXPECT().GetByID(ctx, userID).Return(nil, sql.ErrNoRows).Once()
		_, err := b.GetMonthlyReadingStats(ctx, userID, nil)
		require.ErrorIs(t, err, sql.ErrNoRows)
	})

	t.Run("storage error", func(t *testing.T) {
		t.Parallel()
		b, users, sbs := newBiz(t)
		users.EXPECT().GetByID(ctx, userID).Return(&db.User{ID: userID}, nil).Once()
		sbs.EXPECT().ListMonthlyFinished(ctx, userID, int64(2026)).Return(nil, errors.New("boom")).Once()
		_, err := b.GetMonthlyReadingStats(ctx, userID, nil)
		require.Error(t, err)
	})
}

func TestBusiness_ListBooksOnShelf_PagingAndError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	repo := mocks.NewMockShelfBookRepository(t)
	repo.EXPECT().ListBooksOnShelf(ctx, int64(1), int64(5), int64(10)).
		Return([]db.ListBooksOnShelfRow{{BookID: 3}}, int64(11), nil).Once()
	repo.EXPECT().ListBooksOnShelf(ctx, int64(2), int64(5), int64(0)).
		Return(nil, int64(0), assert.AnError).Once()
	b := &business.Business{Storage: &storage.Storage{ShelfBooks: repo}}

	books, total, err := b.ListBooksOnShelf(ctx, 1, 5, 10)
	require.NoError(t, err)
	assert.Len(t, books, 1)
	assert.Equal(t, int64(11), total)

	_, _, err = b.ListBooksOnShelf(ctx, 2, 5, 0)
	assert.ErrorIs(t, err, assert.AnError)
}
