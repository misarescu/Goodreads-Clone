package server

import (
	"net/http"

	"goodreads-clone.com/internal/business"
)

func (s *Server) handleGetRecommendations(w http.ResponseWriter, r *http.Request) {
	userID, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	limit, err := optionalIntQuery(
		r, "limit", business.DefaultRecommendationLimit, 1, business.MaxRecommendationLimit, true,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid limit")
		return
	}

	recs, err := s.business.GetRecommendations(r.Context(), userID, limit)
	if err != nil {
		handleDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, recs)
}
