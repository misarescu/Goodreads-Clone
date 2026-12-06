package server

import (
	"io/fs"
	"net/http"

	"goodreads-clone.com/static"
)

func (s *Server) registerRoutes() {
	// Health API
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/ready", s.handleReady)
	s.mux.HandleFunc("GET /api/version", s.handleVersion)

	// Feature flags
	s.mux.HandleFunc("GET /api/flags", s.handleFlags)
	s.mux.HandleFunc("/ofrep/v1/", s.handleOFREP)

	// Auth API (behind the login flag)
	s.mux.HandleFunc("POST /api/auth/register", whenLoginEnabled(s.handleRegister))
	s.mux.HandleFunc("POST /api/auth/login", whenLoginEnabled(s.handleLogin))
	s.mux.HandleFunc("POST /api/auth/logout", whenLoginEnabled(s.requireAuth(s.handleLogout)))
	s.mux.HandleFunc("POST /api/auth/password", whenLoginEnabled(s.requireAuth(s.handleChangePassword)))
	s.mux.HandleFunc("GET /api/auth/me", whenLoginEnabled(s.requireAuth(s.handleMe)))

	// Users API
	s.mux.HandleFunc("POST /api/users", s.handleCreateUser)
	s.mux.HandleFunc("GET /api/users/{id}", s.handleGetUserByID)
	s.mux.HandleFunc("GET /api/users/{id}/stats", s.handleGetUserStats)
	s.mux.HandleFunc("GET /api/users/{id}/stats/monthly", s.handleGetUserMonthlyStats)
	s.mux.HandleFunc("GET /api/users", s.handleGetUsers)
	s.mux.HandleFunc("PUT /api/users/{id}", s.handleUpdateUser)
	s.mux.HandleFunc("DELETE /api/users/{id}", s.handleDeleteUser)

	s.mux.HandleFunc("GET /api/users/{id}/recommendations", s.handleGetRecommendations)
	s.mux.HandleFunc("GET /api/users/{id}/shelves/export.csv", s.handleExportShelves)

	// Reading challenges API
	s.mux.HandleFunc("GET /api/users/{id}/challenges", s.handleListChallenges)
	s.mux.HandleFunc("PUT /api/users/{id}/challenges/{year}", s.handleSetChallenge)
	s.mux.HandleFunc("GET /api/users/{id}/challenges/{year}", s.handleGetChallenge)
	s.mux.HandleFunc("DELETE /api/users/{id}/challenges/{year}", s.handleDeleteChallenge)

	// Books API
	s.mux.HandleFunc("POST /api/books", s.handleCreateBook)
	s.mux.HandleFunc("GET /api/books/search", s.handleSearchBooks)
	s.mux.HandleFunc("GET /api/stats/catalog", s.handleCatalogStats)
	s.mux.HandleFunc("GET /api/books/count", s.handleCountBooks)
	s.mux.HandleFunc("GET /api/books/{id}", s.handleGetBookByID)
	s.mux.HandleFunc("GET /api/books", s.handleGetBooks)
	s.mux.HandleFunc("PUT /api/books/{id}", s.handleUpdateBook)
	s.mux.HandleFunc("PUT /api/books/{id}/tags", s.handleSetBookTags)
	s.mux.HandleFunc("GET /api/books/{id}/similar", s.handleListSimilarBooks)
	s.mux.HandleFunc("DELETE /api/books/{id}", s.handleDeleteBook)

	// Tags API
	s.mux.HandleFunc("GET /api/users/{id}/tags", s.handleListUserTags)
	s.mux.HandleFunc("GET /api/tags", s.handleListTags)
	s.mux.HandleFunc("GET /api/tags/{tag}/books", s.handleListTagBooks)

	// Reviews API
	s.mux.HandleFunc("POST /api/books/{id}/reviews", s.handleSaveReview)
	s.mux.HandleFunc("GET /api/books/{id}/reviews", s.handleListReviews)
	s.mux.HandleFunc("GET /api/books/{id}/ratings", s.handleRatingSpread)
	s.mux.HandleFunc("DELETE /api/books/{id}/reviews/{userID}", s.handleDeleteReview)
	s.mux.HandleFunc("GET /api/users/{id}/reviews", s.handleListUserReviews)

	// Shelves API
	s.mux.HandleFunc("POST /api/shelves", s.handleCreateShelf)
	s.mux.HandleFunc("GET /api/shelves/{id}", s.handleGetShelfByID)
	s.mux.HandleFunc("GET /api/users/{userID}/shelves", s.handleGetUserShelves)
	s.mux.HandleFunc("PUT /api/shelves/{id}", s.handleUpdateShelf)
	s.mux.HandleFunc("DELETE /api/shelves/{id}", s.handleDeleteShelf)

	s.mux.HandleFunc("POST /api/shelves/{id}/books", s.handleAddBookToShelf)
	s.mux.HandleFunc("GET /api/shelves/{id}/books", s.handleListShelfBooks)
	s.mux.HandleFunc("DELETE /api/shelves/{id}/books/{bookID}", s.handleRemoveBookFromShelf)
	s.mux.HandleFunc("PUT /api/shelves/{id}/books/{bookID}/progress", s.handleUpdateShelfBookProgress)
	s.mux.HandleFunc("POST /api/shelves/{id}/books/{bookID}/move", s.handleMoveShelfBook)

	// Unknown API routes
	s.mux.HandleFunc("/api/", s.handleAPINotFound)

	// Static files
	s.registerStaticFiles()
}

func (s *Server) handleAPINotFound(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
}

func (s *Server) registerStaticFiles() {
	root := s.staticFS
	if root == nil {
		root = static.Files
	}
	dist, err := fs.Sub(root, "dist")
	if err != nil {
		panic(err)
	}

	fileServer := http.FileServer(http.FS(dist))
	s.mux.Handle("/", fileServer)
}
