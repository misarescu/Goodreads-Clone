package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goodreads-clone.com/internal/flags"
)

func TestFlagsEndpointDefaultsAndVisitorCookie(t *testing.T) {
	flags.Register("test-flag", false)
	t.Cleanup(func() { flags.Unregister("test-flag") })
	s := newRoutedServer()

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/flags", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"flags":{"test-flag":false}}`, rec.Body.String())
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	c := cookies[0]
	assert.Equal(t, "gr_visitor", c.Name)
	assert.NotEmpty(t, c.Value)
	assert.Equal(t, "/", c.Path)
	assert.Equal(t, 365*24*60*60, c.MaxAge)
	assert.Equal(t, http.SameSiteLaxMode, c.SameSite)

	// A request that has the cookie keeps it.
	req := httptest.NewRequest(http.MethodGet, "/api/flags", nil)
	req.AddCookie(&http.Cookie{Name: "gr_visitor", Value: "mine"})
	req.AddCookie(&http.Cookie{Name: "gr_user", Value: "a@b.c"})
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Result().Cookies())
}

func TestOFREPWithoutURLIs404(t *testing.T) {
	t.Setenv("FLAGD_OFREP_URL", "")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ofrep/v1/evaluate/flags/x", strings.NewReader("{}"))
	newRoutedServer().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestOFREPProxies(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotMethod, gotPath, gotBody = r.Method, r.URL.Path, string(b)
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte(`{"key":"x"}`))
	}))
	defer up.Close()
	t.Setenv("FLAGD_OFREP_URL", up.URL)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ofrep/v1/evaluate/flags/x", strings.NewReader(`{"context":{}}`))
	newRoutedServer().ServeHTTP(rec, req)
	assert.Equal(t, http.StatusTeapot, rec.Code)
	assert.JSONEq(t, `{"key":"x"}`, rec.Body.String())
	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/ofrep/v1/evaluate/flags/x", gotPath)
	assert.JSONEq(t, `{"context":{}}`, gotBody)
}
