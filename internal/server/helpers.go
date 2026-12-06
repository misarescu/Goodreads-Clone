package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := struct{ Error any }{Error: message}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Error encoding JSON error response: %v", err)
	}
}

func decodeJSON(r *http.Request, target any) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}
	return nil
}

func parseID(r *http.Request, paramName string) (int64, error) {
	idStr := r.PathValue(paramName)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing ID parameter %q: %w", paramName, err)
	}
	return id, nil
}

func handleDBError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}

	log.Printf("Database error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

var errInvalidQueryInt = errors.New("invalid integer query parameter")

// optionalIntQuery reads an optional integer query parameter. A missing or
// empty parameter yields def. A value that is not an integer or is below lo
// yields errInvalidQueryInt. A value above hi is clamped to hi when clamp is
// true, otherwise it yields errInvalidQueryInt.
func optionalIntQuery(r *http.Request, name string, def, lo, hi int64, clamp bool) (int64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < lo {
		return 0, errInvalidQueryInt
	}
	if v > hi {
		if !clamp {
			return 0, errInvalidQueryInt
		}
		v = hi
	}
	return v, nil
}

func getPaginationParams(r *http.Request) (limit, offset int64) {
	limit, err := optionalIntQuery(r, "limit", 20, 1, 100, true)
	if err != nil {
		limit = 20
	}

	offset, err = optionalIntQuery(r, "offset", 0, 0, math.MaxInt64, true)
	if err != nil {
		offset = 0
	}

	return limit, offset
}
