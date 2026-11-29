package server

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"goodreads-clone.com/internal/flags"
)

const (
	visitorCookie = "gr_visitor"
	userCookie    = "gr_user"
)

// handleFlags returns every known flag evaluated for the request's visitor
// (targetingKey) and user (email).
func (s *Server) handleFlags(w http.ResponseWriter, r *http.Request) {
	visitor := ""
	if c, err := r.Cookie(visitorCookie); err == nil && c.Value != "" {
		visitor = c.Value
	} else {
		buf := make([]byte, 16)
		_, _ = rand.Read(buf)
		visitor = hex.EncodeToString(buf)
		http.SetCookie(w, &http.Cookie{
			Name:     visitorCookie,
			Value:    visitor,
			Path:     "/",
			MaxAge:   365 * 24 * 60 * 60,
			SameSite: http.SameSiteLaxMode,
		})
	}
	email := ""
	if c, err := r.Cookie(userCookie); err == nil {
		email = c.Value
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"flags": flags.Evaluate(r.Context(), flags.EvaluationContext(visitor, email)),
	})
}

// handleOFREP reverse-proxies /ofrep/v1/ to FLAGD_OFREP_URL, and answers 404
// when it is not set or invalid.
func (s *Server) handleOFREP(w http.ResponseWriter, r *http.Request) {
	target, err := url.Parse(os.Getenv("FLAGD_OFREP_URL"))
	if err != nil || target.Host == "" {
		http.NotFound(w, r)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ServeHTTP(w, r)
}
