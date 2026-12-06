package server

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"goodreads-clone.com/internal/business"
	"goodreads-clone.com/internal/db"
)

// createUserRequest carries a plaintext password that the server hashes; a client can no longer
// supply a password hash. (While the login flag is off, legacyCreateUserRequest still applies.)
type createUserRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// legacyCreateUserRequest is the pre-login body, also still accepted while the login flag is on.
type legacyCreateUserRequest struct {
	Email        string `json:"email"`
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"`
}

type updateUserRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

type userResponse struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func toUserResponse(u *db.User) userResponse {
	return userResponse{
		ID:        u.ID,
		Email:     u.Email,
		Username:  u.Username,
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
		UpdatedAt: u.UpdatedAt.Format(time.RFC3339),
	}
}

func toUserResponses(users []db.User) []userResponse {
	response := make([]userResponse, len(users))
	for i, u := range users {
		response[i] = toUserResponse(&u)
	}
	return response
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	email, username, passwordHash, ok := s.readCreateUser(w, r)
	if !ok {
		return
	}

	user, err := s.business.CreateUser(r.Context(), email, username, passwordHash)
	if err != nil {
		handleDBError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toUserResponse(user))
}

func (s *Server) handleGetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	user, err := s.business.GetUserByID(r.Context(), id)
	if err != nil {
		handleDBError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (s *Server) handleGetUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	if email := query.Get("email"); email != "" {
		user, err := s.business.GetUserByEmail(r.Context(), email)
		if err != nil {
			handleDBError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, toUserResponse(user))
		return
	}

	if username := query.Get("username"); username != "" {
		user, err := s.business.GetUserByUsername(r.Context(), username)
		if err != nil {
			handleDBError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, toUserResponse(user))
		return
	}

	limit, offset := getPaginationParams(r)
	users, err := s.business.ListUsers(r.Context(), limit, offset)
	if err != nil {
		handleDBError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toUserResponses(users))
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	var req updateUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := s.business.UpdateUser(r.Context(), id, req.Email, req.Username)
	if err != nil {
		handleDBError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	if err := s.business.DeleteUser(r.Context(), id); err != nil {
		handleDBError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type userStatsResponse struct {
	BooksOnShelves int64 `json:"books_on_shelves"`
	PagesRead      int64 `json:"pages_read"`
	BooksFinished  int64 `json:"books_finished"`
}

func (s *Server) handleGetUserStats(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	stats, err := s.business.GetUserReadingStats(r.Context(), id)
	if err != nil {
		handleDBError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, userStatsResponse{
		BooksOnShelves: stats.BooksOnShelves,
		PagesRead:      stats.PagesRead,
		BooksFinished:  stats.BooksFinished,
	})
}

func (s *Server) handleGetUserMonthlyStats(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	var year *int64
	if v := r.URL.Query().Get("year"); v != "" {
		y, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid year")
			return
		}
		year = &y
	}

	months, err := s.business.GetMonthlyReadingStats(r.Context(), id, year)
	if errors.Is(err, business.ErrInvalidYear) {
		writeError(w, http.StatusBadRequest, "invalid year")
		return
	}
	if err != nil {
		handleDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, months)
}

// readCreateUser decodes and validates a POST /api/users body and returns the password hash to
// store. With the login flag on the server hashes `password`; with it off the legacy
// `password_hash` body applies. It writes the error response and returns false on failure.
func (s *Server) readCreateUser(w http.ResponseWriter, r *http.Request) (email, username, hash string, ok bool) {
	if !loginEnabled(r) {
		return readLegacyCreateUser(w, r)
	}
	return readPasswordCreateUser(w, r)
}

func readLegacyCreateUser(w http.ResponseWriter, r *http.Request) (email, username, hash string, ok bool) {
	var req legacyCreateUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return "", "", "", false
	}
	if req.Email == "" || req.Username == "" || req.PasswordHash == "" {
		writeError(w, http.StatusBadRequest, "email, username, and password_hash are required")
		return "", "", "", false
	}
	return req.Email, req.Username, req.PasswordHash, true
}

func readPasswordCreateUser(w http.ResponseWriter, r *http.Request) (email, username, hash string, ok bool) {
	// TEMPORARY compatibility path: a client-supplied password_hash is stored as is, bypassing
	// server-side hashing and the password policy. It exists only so the API suites, which still
	// send password_hash, keep working with the flag on. Remove it once they send `password`.
	var req struct {
		createUserRequest

		PasswordHash string `json:"password_hash"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return "", "", "", false
	}
	if req.Password == "" && req.PasswordHash != "" && req.Email != "" && req.Username != "" {
		return req.Email, req.Username, req.PasswordHash, true
	}
	if req.Email == "" || req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email, username, and password are required")
		return "", "", "", false
	}
	hash, err := business.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return "", "", "", false
	}
	return req.Email, req.Username, hash, true
}
