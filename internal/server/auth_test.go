package server

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"goodreads-clone.com/internal/business"
	"goodreads-clone.com/internal/db"
	"goodreads-clone.com/internal/mocks"
	"goodreads-clone.com/internal/storage"
)

func setLoginFlag(t *testing.T, on bool) {
	t.Helper()
	p := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"login": {
			Key: "login", State: memprovider.Enabled, DefaultVariant: "v",
			Variants: map[string]any{"v": on},
		},
	})
	require.NoError(t, openfeature.SetProviderAndWait(p))
	t.Cleanup(func() { _ = openfeature.SetProviderAndWait(openfeature.NoopProvider{}) })
}

func newAuthServer(t *testing.T) (*Server, *mocks.MockUserRepository, *mocks.MockSessionRepository) {
	t.Helper()
	users := mocks.NewMockUserRepository(t)
	sessions := mocks.NewMockSessionRepository(t)
	s := &Server{
		business: &business.Business{Storage: &storage.Storage{Users: users, Sessions: sessions}},
		mux:      http.NewServeMux(),
	}
	s.registerRoutes()
	return s, users, sessions
}

func doAuth(s *Server, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestAuthFlagOff(t *testing.T) {
	s, _, _ := newAuthServer(t)
	for _, c := range []struct{ method, path string }{
		{"POST", "/api/auth/register"}, {"POST", "/api/auth/login"},
		{"POST", "/api/auth/logout"}, {"POST", "/api/auth/password"}, {"GET", "/api/auth/me"},
	} {
		assert.Equal(t, http.StatusNotFound, doAuth(s, c.method, c.path, `{}`, "x").Code, c.path)
	}
}

func TestRegisterHandler(t *testing.T) {
	setLoginFlag(t, true)
	s, users, sessions := newAuthServer(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	users.EXPECT().Create(mock.Anything, "ann@users.local", "ann", mock.Anything).
		Return(&db.User{ID: 4, Username: "ann", Email: "ann@users.local", CreatedAt: now, UpdatedAt: now}, nil)
	sessions.EXPECT().Create(mock.Anything, mock.Anything, int64(4), business.SessionTTL).Return(&db.Session{}, nil)

	rec := doAuth(s, "POST", "/api/auth/register", `{"username":"ann","password":"password1"}`, "")
	require.Equal(t, http.StatusCreated, rec.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp["token"])
	assert.NotEmpty(t, resp["expires_at"])
	user := resp["user"].(map[string]any)
	assert.Equal(t, "ann", user["username"])
	assert.NotContains(t, user, "password_hash")
}

func TestRegisterHandlerErrors(t *testing.T) {
	setLoginFlag(t, true)
	for name, body := range map[string]string{
		"empty username": `{"username":"","password":"password1"}`,
		"short password": `{"username":"ann","password":"short"}`,
		"bad body":       `nope`,
		"unknown field":  `{"username":"ann","password":"password1","email":"x"}`,
	} {
		t.Run(name, func(t *testing.T) {
			s, _, _ := newAuthServer(t)
			assert.Equal(t, http.StatusBadRequest, doAuth(s, "POST", "/api/auth/register", body, "").Code)
		})
	}
}

func TestLoginHandler(t *testing.T) {
	setLoginFlag(t, true)
	hash, _ := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)

	t.Run("success", func(t *testing.T) {
		s, users, sessions := newAuthServer(t)
		users.EXPECT().GetByUsername(mock.Anything, "bob").
			Return(&db.User{ID: 2, Username: "bob", PasswordHash: string(hash)}, nil)
		sessions.EXPECT().Create(mock.Anything, mock.Anything, int64(2), business.SessionTTL).Return(&db.Session{}, nil)
		rec := doAuth(s, "POST", "/api/auth/login", `{"username":"bob","password":"password1"}`, "")
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"token"`)
	})
	t.Run("generic 401", func(t *testing.T) {
		s, users, _ := newAuthServer(t)
		users.EXPECT().GetByUsername(mock.Anything, "bob").
			Return(&db.User{ID: 2, PasswordHash: string(hash)}, nil)
		wrong := doAuth(s, "POST", "/api/auth/login", `{"username":"bob","password":"wrongwrong"}`, "")
		users.EXPECT().GetByUsername(mock.Anything, "ghost").Return(nil, sql.ErrNoRows)
		unknown := doAuth(s, "POST", "/api/auth/login", `{"username":"ghost","password":"password1"}`, "")
		bad := doAuth(s, "POST", "/api/auth/login", `nope`, "")
		assert.Equal(t, http.StatusUnauthorized, wrong.Code)
		assert.Equal(t, http.StatusUnauthorized, unknown.Code)
		assert.Equal(t, http.StatusUnauthorized, bad.Code)
		assert.Equal(t, wrong.Body.String(), unknown.Body.String())
	})
}

func TestMeAndLogoutHandlers(t *testing.T) {
	setLoginFlag(t, true)
	h := business.HashToken("tok")

	t.Run("me", func(t *testing.T) {
		s, _, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, h).Return(&db.User{ID: 1, Username: "ann"}, nil)
		rec := doAuth(s, "GET", "/api/auth/me", "", "tok")
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"username":"ann"`)
	})
	t.Run("me without token or with unknown token", func(t *testing.T) {
		s, _, sessions := newAuthServer(t)
		assert.Equal(t, http.StatusUnauthorized, doAuth(s, "GET", "/api/auth/me", "", "").Code)
		sessions.EXPECT().GetUser(mock.Anything, business.HashToken("bad")).Return(nil, sql.ErrNoRows)
		assert.Equal(t, http.StatusUnauthorized, doAuth(s, "GET", "/api/auth/me", "", "bad").Code)
	})
	t.Run("logout", func(t *testing.T) {
		s, _, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, h).Return(&db.User{ID: 1}, nil)
		sessions.EXPECT().Delete(mock.Anything, h).Return(true, nil)
		assert.Equal(t, http.StatusNoContent, doAuth(s, "POST", "/api/auth/logout", "", "tok").Code)
	})
	t.Run("logout without token", func(t *testing.T) {
		s, _, _ := newAuthServer(t)
		assert.Equal(t, http.StatusUnauthorized, doAuth(s, "POST", "/api/auth/logout", "", "").Code)
	})
}

func TestCreateUserPasswordHash(t *testing.T) {
	t.Run("flag on rejects password_hash and hashes password", func(t *testing.T) {
		setLoginFlag(t, true)
		s, users, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, business.HashToken("tok")).Return(&db.User{ID: 9}, nil)
		rec := doAuth(s, "POST", "/api/users", `{"email":"a@b.c","username":"a","password_hash":"x"}`, "tok")
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		users.EXPECT().Create(mock.Anything, "a@b.c", "a", mock.MatchedBy(func(h string) bool {
			return bcrypt.CompareHashAndPassword([]byte(h), []byte("password1")) == nil
		})).Return(&db.User{ID: 1}, nil)
		rec = doAuth(s, "POST", "/api/users", `{"email":"a@b.c","username":"a","password":"password1"}`, "tok")
		assert.Equal(t, http.StatusCreated, rec.Code)

		rec = doAuth(s, "POST", "/api/users", `{"email":"a@b.c","username":"a","password":"short"}`, "tok")
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
	t.Run("flag off keeps legacy body", func(t *testing.T) {
		s, users, _ := newAuthServer(t)
		users.EXPECT().Create(mock.Anything, "a@b.c", "a", "x").Return(&db.User{ID: 1}, nil)
		rec := doAuth(s, "POST", "/api/users", `{"email":"a@b.c","username":"a","password_hash":"x"}`, "")
		assert.Equal(t, http.StatusCreated, rec.Code)
	})
}

func TestAuthMiddleware(t *testing.T) {
	protected := []struct{ method, path string }{
		{"GET", "/api/books"}, {"GET", "/api/users/1"}, {"POST", "/api/shelves"},
		{"GET", "/api/nope"}, {"GET", "/api/auth/register"},
	}
	t.Run("flag off leaves the API open", func(t *testing.T) {
		setLoginFlag(t, false)
		s, _, _ := newAuthServer(t)
		assert.Equal(t, http.StatusNotFound, doAuth(s, "GET", "/api/nope", "", "").Code)
	})
	t.Run("flag on", func(t *testing.T) {
		setLoginFlag(t, true)
		s, _, sessions := newAuthServer(t)
		for _, c := range protected {
			rec := doAuth(s, c.method, c.path, "", "")
			assert.Equal(t, http.StatusUnauthorized, rec.Code, c.path)
			assert.Equal(t, "Bearer", rec.Header().Get("WWW-Authenticate"))
		}
		sessions.EXPECT().GetUser(mock.Anything, business.HashToken("bad")).Return(nil, sql.ErrNoRows).Once()
		assert.Equal(t, http.StatusUnauthorized, doAuth(s, "GET", "/api/books", "", "bad").Code)

		// Public routes are not blocked (they answer something other than 401).
		for _, c := range []struct{ method, path string }{
			{"GET", "/api/health"}, {"GET", "/api/version"}, {"GET", "/api/flags"},
			{"GET", "/ofrep/v1/x"}, {"GET", "/"},
			{"POST", "/api/auth/register"},
		} {
			assert.NotEqual(t, http.StatusUnauthorized, doAuth(s, c.method, c.path, `{}`, "").Code, c.path)
		}
	})
	t.Run("valid token reaches the handler with the user", func(t *testing.T) {
		setLoginFlag(t, true)
		s, _, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, business.HashToken("good")).
			Return(&db.User{ID: 3, Username: "ann"}, nil).Once()
		rec := doAuth(s, "GET", "/api/auth/me", "", "good")
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "ann")
	})
}

func TestAuthMiddlewareLoginIsPublic(t *testing.T) {
	setLoginFlag(t, true)
	s, users, _ := newAuthServer(t)
	users.EXPECT().GetByUsername(mock.Anything, "ann").Return(nil, sql.ErrNoRows)
	rec := doAuth(s, "POST", "/api/auth/login", `{"username":"ann","password":"x"}`, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"Error":"invalid credentials"}`, rec.Body.String())
}

func TestChangePasswordHandler(t *testing.T) {
	setLoginFlag(t, true)
	h := business.HashToken("tok")
	hash, err := bcrypt.GenerateFromPassword([]byte("oldpassword"), bcrypt.MinCost)
	require.NoError(t, err)
	user := &db.User{ID: 3, Username: "ann", PasswordHash: string(hash)}
	const path = "/api/auth/password"

	t.Run("success keeps current token", func(t *testing.T) {
		s, users, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, h).Return(user, nil)
		users.EXPECT().UpdatePassword(mock.Anything, int64(3), mock.Anything).Return(nil)
		sessions.EXPECT().DeleteUserExcept(mock.Anything, int64(3), h).Return(int64(2), nil)
		rec := doAuth(s, "POST", path, `{"current_password":"oldpassword","new_password":"newpassword"}`, "tok")
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})
	t.Run("wrong current password", func(t *testing.T) {
		s, _, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, h).Return(user, nil)
		rec := doAuth(s, "POST", path, `{"current_password":"nope","new_password":"newpassword"}`, "tok")
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
	t.Run("weak new password", func(t *testing.T) {
		s, _, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, h).Return(user, nil)
		rec := doAuth(s, "POST", path, `{"current_password":"oldpassword","new_password":"short"}`, "tok")
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
	t.Run("bad body", func(t *testing.T) {
		s, _, sessions := newAuthServer(t)
		sessions.EXPECT().GetUser(mock.Anything, h).Return(user, nil)
		assert.Equal(t, http.StatusBadRequest, doAuth(s, "POST", path, `x`, "tok").Code)
	})
	t.Run("unauthenticated", func(t *testing.T) {
		s, _, _ := newAuthServer(t)
		assert.Equal(t, http.StatusUnauthorized, doAuth(s, "POST", path, `{}`, "").Code)
	})
}
