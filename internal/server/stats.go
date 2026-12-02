package server

import "net/http"

// handleCatalogStats returns the number of books, of distinct authors and of reviews in the catalog.
func (s *Server) handleCatalogStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.business.CatalogStats(r.Context())
	if err != nil {
		handleDBError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, stats)
}
