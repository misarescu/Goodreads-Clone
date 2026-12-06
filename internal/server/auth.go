package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/open-feature/go-sdk/openfeature"

	"goodreads-clone.com/internal/business"
	"goodreads-clone.com/internal/db"
	"goodreads-clone.com/internal/flags"
)

// loginFlag gates the auth API and the password-based POST /api/users.
const loginFlag = "login"

// loginEnabled evaluates the login flag for the request's visitor; it is off by default.
func loginEnabled(r *http.Request) bool {
	visitor := ""
	if c, err := r.Cookie(visitorCookie); err == nil {
		visitor = c.Value
	}
	v, err := openfeature.NewClient("goodreads").BooleanValue(
		r.Context(), loginFlag, false, flags.EvaluationContext(visitor, ""))
	return err == nil && v
}

// whenLoginEnabled answers 404 (as for an unknown route) while the login flag is off.
func whenLoginEnabled(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !loginEnabled(r) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		next(w, r)
	}
}

type authCtxKey struct{}

type authInfo struct {
	user  *db.User
	token string
}

// currentUser returns the user authenticated by requireAuth for r, or nil when there is none.
func currentUser(r *http.Request) *db.User {
	if a, ok := r.Context().Value(authCtxKey{}).(authInfo); ok {
		return a.user
	}
	return nil
}

// bearerToken extracts the token of an "Authorization: Bearer <token>" header.
func bearerToken(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

// authenticate resolves the request's bearer token to its user and token.
func (s *Server) authenticate(r *http.Request) (*db.User, string, error) {
	token := bearerToken(r)
	if token == "" {
		return nil, "", business.ErrUnauthenticated
	}
	user, err := s.business.UserForToken(r.Context(), token)
	if err != nil {
		return nil, "", fmt.Errorf("resolving bearer token: %w", err)
	}
	return user, token, nil
}

// requireAuth runs next only for a valid bearer token, making currentUser(r) available to it.
// Later endpoints that need a signed-in user wrap their handler with it.
func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r) != nil { // already authenticated by authMiddleware
			next(w, r)
			return
		}
		user, token, err := s.authenticate(r)
		if err != nil {
			if errors.Is(err, business.ErrUnauthenticated) {
				writeUnauthorized(w)
				return
			}
			log.Printf("Authentication error: %v", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		ctx := context.WithValue(r.Context(), authCtxKey{}, authInfo{user: user, token: token})
		next(w, r.WithContext(ctx))
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, "unauthorized")
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type authResponse struct {
	Token     string       `json:"token"`
	ExpiresAt string       `json:"expires_at"`
	User      userResponse `json:"user"`
}

func writeSession(w http.ResponseWriter, status int, sess *business.Session) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, authResponse{
		Token:     sess.Token,
		ExpiresAt: sess.ExpiresAt.Format(time.RFC3339),
		User:      toUserResponse(sess.User),
	})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sess, err := s.business.Register(r.Context(), req.Username, req.Password)
	switch {
	case errors.Is(err, business.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, business.ErrUsernameTaken):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		handleDBError(w, err)
	default:
		writeSession(w, http.StatusCreated, sess)
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	sess, err := s.business.Login(r.Context(), req.Username, req.Password)
	switch {
	case errors.Is(err, business.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid credentials")
	case err != nil:
		handleDBError(w, err)
	default:
		writeSession(w, http.StatusOK, sess)
	}
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	a, _ := r.Context().Value(authCtxKey{}).(authInfo)
	if err := s.business.Logout(r.Context(), a.token); err != nil {
		handleDBError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, toUserResponse(currentUser(r)))
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	a, _ := r.Context().Value(authCtxKey{}).(authInfo)
	err := s.business.ChangePassword(r.Context(), a.user, a.token, req.CurrentPassword, req.NewPassword)
	switch {
	case errors.Is(err, business.ErrWrongPassword):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, business.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		handleDBError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
