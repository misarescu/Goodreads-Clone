package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"

	"goodreads-clone.com/internal/business"
	"goodreads-clone.com/internal/mocks"
	"goodreads-clone.com/internal/storage"
)

func newStatsServer(repo *mocks.MockBookRepository, reviews *mocks.MockReviewRepository) *Server {
	s := &Server{
		business: &business.Business{Storage: &storage.Storage{Books: repo, Reviews: reviews}},
		mux:      http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func TestHandleCatalogStats(t *testing.T) {
	repo := mocks.NewMockBookRepository(t)
	reviews := mocks.NewMockReviewRepository(t)
	repo.EXPECT().Count(mock.Anything).Return(5, nil)
	reviews.EXPECT().Count(mock.Anything).Return(7, nil)
	repo.EXPECT().CountAuthors(mock.Anything).Return(3, nil)

	rec := httptest.NewRecorder()
	newStatsServer(repo, reviews).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stats/catalog", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != contentTypeJSON {
		t.Errorf("Content-Type = %q", ct)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"books":5,"authors":3,"reviews":7}` {
		t.Errorf("body = %q", got)
	}
}

func TestHandleCatalogStatsEmpty(t *testing.T) {
	repo := mocks.NewMockBookRepository(t)
	reviews := mocks.NewMockReviewRepository(t)
	repo.EXPECT().Count(mock.Anything).Return(0, nil)
	reviews.EXPECT().Count(mock.Anything).Return(0, nil)
	repo.EXPECT().CountAuthors(mock.Anything).Return(0, nil)

	rec := httptest.NewRecorder()
	newStatsServer(repo, reviews).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stats/catalog", nil))

	if got := strings.TrimSpace(rec.Body.String()); got != `{"books":0,"authors":0,"reviews":0}` {
		t.Errorf("body = %q", got)
	}
}

func TestHandleCatalogStatsErrors(t *testing.T) {
	t.Run("books count fails", func(t *testing.T) {
		repo := mocks.NewMockBookRepository(t)
		reviews := mocks.NewMockReviewRepository(t)
		repo.EXPECT().Count(mock.Anything).Return(0, errors.New("boom"))
		rec := httptest.NewRecorder()
		newStatsServer(repo, reviews).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stats/catalog", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
	})
	t.Run("authors count fails", func(t *testing.T) {
		repo := mocks.NewMockBookRepository(t)
		reviews := mocks.NewMockReviewRepository(t)
		repo.EXPECT().Count(mock.Anything).Return(1, nil)
		repo.EXPECT().CountAuthors(mock.Anything).Return(0, errors.New("boom"))
		rec := httptest.NewRecorder()
		newStatsServer(repo, reviews).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stats/catalog", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
	})
}

func TestHandleCatalogStatsReviewsCountFails(t *testing.T) {
	repo := mocks.NewMockBookRepository(t)
	reviews := mocks.NewMockReviewRepository(t)
	repo.EXPECT().Count(mock.Anything).Return(1, nil)
	repo.EXPECT().CountAuthors(mock.Anything).Return(1, nil)
	reviews.EXPECT().Count(mock.Anything).Return(0, errors.New("boom"))
	rec := httptest.NewRecorder()
	newStatsServer(repo, reviews).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stats/catalog", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}
