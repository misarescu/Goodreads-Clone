package server

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestChallengePut(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
	}{
		{"create", "/api/users/1/challenges/2026", `{"goal":24}`, http.StatusOK},
		{"min", "/api/users/1/challenges/2026", `{"goal":1}`, http.StatusOK},
		{"max", "/api/users/1/challenges/2026", `{"goal":1000}`, http.StatusOK},
		{"zero", "/api/users/1/challenges/2026", `{"goal":0}`, http.StatusBadRequest},
		{"too big", "/api/users/1/challenges/2026", `{"goal":1001}`, http.StatusBadRequest},
		{"missing goal", "/api/users/1/challenges/2026", `{}`, http.StatusBadRequest},
		{"bad body", "/api/users/1/challenges/2026", `{nope`, http.StatusBadRequest},
		{"bad year", "/api/users/1/challenges/abc", `{"goal":5}`, http.StatusBadRequest},
		{"bad user", "/api/users/x/challenges/2026", `{"goal":5}`, http.StatusBadRequest},
		{"unknown user", "/api/users/99/challenges/2026", `{"goal":5}`, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newShelfBooksServer(t)
			rec := doRequest(s, http.MethodPut, tt.path, tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body)
			}
		})
	}
}

func TestChallengePutUpdates(t *testing.T) {
	s := newShelfBooksServer(t)
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2026", `{"goal":24}`)
	rec := doRequest(s, http.MethodPut, "/api/users/1/challenges/2026", `{"goal":30}`)
	if got := strings.TrimSpace(rec.Body.String()); got != `{"year":2026,"goal":30}` {
		t.Errorf("body = %s", got)
	}
	var n int
	if err := s.business.Storage.DB().QueryRow(`SELECT COUNT(*) FROM reading_challenges`).Scan(&n); err != nil || n != 1 {
		t.Errorf("rows = %d, err = %v", n, err)
	}
}

func TestChallengeGet(t *testing.T) {
	// 2026-07-02 12:00 UTC is exactly half of the 365-day year (182.5 days).
	s := newShelfBooksServer(t)
	s.business.Now = func() time.Time { return time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC) }

	exec := func(q string) {
		t.Helper()
		if _, err := s.business.Storage.DB().Exec(q); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
	}
	exec(`INSERT INTO books (title, author) VALUES ('B2', 'A'), ('B3', 'A'), ('B4', 'A')`)
	exec(`INSERT INTO shelves (user_id, name) VALUES (1, 'Other')`)
	exec(`INSERT INTO shelf_books (shelf_id, book_id, finished_at) VALUES
		(1, 1, '2026-03-01 10:00:00'),
		(2, 1, '2026-03-02 10:00:00'),
		(1, 2, '2026-12-31 23:59:59'),
		(1, 3, '2025-12-31 23:59:59'),
		(1, 4, NULL)`)

	doRequest(s, http.MethodPut, "/api/users/1/challenges/2026", `{"goal":25}`)
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2025", `{"goal":10}`)
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2027", `{"goal":10}`)

	tests := []struct {
		name       string
		path       string
		wantStatus int
		want       string
	}{
		{"current year", "/api/users/1/challenges/2026", 200,
			`{"year":2026,"goal":25,"finished":2,"expected_by_now":12,"ahead_by":-10,"books":[` +
				`{"id":2,"title":"B2","author":"A","finished_at":"2026-12-31T23:59:59Z"},` +
				`{"id":1,"title":"Title","author":"Author","finished_at":"2026-03-01T10:00:00Z"}]}`},
		{"past year", "/api/users/1/challenges/2025", 200,
			`{"year":2025,"goal":10,"finished":1,"expected_by_now":10,"ahead_by":-9,"books":[` +
				`{"id":3,"title":"B3","author":"A","finished_at":"2025-12-31T23:59:59Z"}]}`},
		{"future year", "/api/users/1/challenges/2027", 200,
			`{"year":2027,"goal":10,"finished":0,"expected_by_now":0,"ahead_by":0,"books":[]}`},
		{"no challenge", "/api/users/1/challenges/2024", 404, ""},
		{"unknown user", "/api/users/99/challenges/2026", 404, ""},
		{"bad year", "/api/users/1/challenges/abc", 400, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(s, http.MethodGet, tt.path, "")
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.want != "" && strings.TrimSpace(rec.Body.String()) != tt.want {
				t.Errorf("body = %s, want %s", rec.Body, tt.want)
			}
		})
	}
}

func TestChallengeList(t *testing.T) {
	s := newShelfBooksServer(t)
	s.business.Now = func() time.Time { return time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC) }

	rec := doRequest(s, http.MethodGet, "/api/users/1/challenges", "")
	wantEmpty := `{"challenges":[],"total":0,"limit":20,"offset":0}`
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != wantEmpty {
		t.Fatalf("empty: status = %d, body = %s", rec.Code, rec.Body)
	}

	if _, err := s.business.Storage.DB().Exec(
		`INSERT INTO shelf_books (shelf_id, book_id, finished_at) VALUES (1, 1, '2025-03-01 10:00:00')`,
	); err != nil {
		t.Fatal(err)
	}
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2025", `{"goal":10}`)
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2027", `{"goal":10}`)
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2026", `{"goal":25}`)

	rec = doRequest(s, http.MethodGet, "/api/users/1/challenges", "")
	want := `{"challenges":[{"year":2027,"goal":10,"finished":0,"expected_by_now":0,"ahead_by":0},` +
		`{"year":2026,"goal":25,"finished":0,"expected_by_now":12,"ahead_by":-12},` +
		`{"year":2025,"goal":10,"finished":1,"expected_by_now":10,"ahead_by":-9}],` +
		`"total":3,"limit":20,"offset":0}`
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("status = %d, body = %s, want %s", rec.Code, rec.Body, want)
	}

	if rec := doRequest(s, http.MethodGet, "/api/users/99/challenges", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown user: status = %d", rec.Code)
	}
	if rec := doRequest(s, http.MethodGet, "/api/users/x/challenges", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("bad user: status = %d", rec.Code)
	}
}

func TestChallengeDelete(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"existing", "/api/users/1/challenges/2026", http.StatusNoContent},
		{"no challenge for year", "/api/users/1/challenges/2025", http.StatusNotFound},
		{"unknown user", "/api/users/99/challenges/2026", http.StatusNotFound},
		{"bad year", "/api/users/1/challenges/abc", http.StatusBadRequest},
		{"bad user", "/api/users/x/challenges/2026", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newShelfBooksServer(t)
			doRequest(s, http.MethodPut, "/api/users/1/challenges/2026", `{"goal":24}`)
			rec := doRequest(s, http.MethodDelete, tt.path, "")
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body)
			}
		})
	}
}

func TestChallengeDeleteRemoves(t *testing.T) {
	s := newShelfBooksServer(t)
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2026", `{"goal":24}`)
	doRequest(s, http.MethodPut, "/api/users/1/challenges/2027", `{"goal":10}`)
	doRequest(s, http.MethodDelete, "/api/users/1/challenges/2026", "")
	if rec := doRequest(s, http.MethodGet, "/api/users/1/challenges/2026", ""); rec.Code != http.StatusNotFound {
		t.Errorf("deleted challenge GET = %d", rec.Code)
	}
	if rec := doRequest(s, http.MethodGet, "/api/users/1/challenges/2027", ""); rec.Code != http.StatusOK {
		t.Errorf("other year GET = %d", rec.Code)
	}
	if rec := doRequest(s, http.MethodDelete, "/api/users/1/challenges/2026", ""); rec.Code != http.StatusNotFound {
		t.Errorf("second delete = %d", rec.Code)
	}
}

func TestChallengeListPagination(t *testing.T) {
	s := newShelfBooksServer(t)
	for _, y := range []string{"2025", "2026", "2027"} {
		doRequest(s, http.MethodPut, "/api/users/1/challenges/"+y, `{"goal":10}`)
	}

	tests := []struct {
		name                 string
		query                string
		years                []int
		total, limit, offset int64
	}{
		{"default", "", []int{2027, 2026, 2025}, 3, 20, 0},
		{"custom", "?limit=1&offset=1", []int{2026}, 3, 1, 1},
		{"offset past end", "?offset=10", []int{}, 3, 20, 10},
		{"invalid limit falls back", "?limit=abc", []int{2027, 2026, 2025}, 3, 20, 0},
		{"zero limit falls back", "?limit=0", []int{2027, 2026, 2025}, 3, 20, 0},
		{"limit capped", "?limit=1000", []int{2027, 2026, 2025}, 3, 100, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(s, http.MethodGet, "/api/users/1/challenges"+tt.query, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body)
			}
			var got struct {
				Challenges []struct {
					Year int `json:"year"`
				} `json:"challenges"`
				Total, Limit, Offset int64
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			years := make([]int, 0, len(got.Challenges))
			for _, c := range got.Challenges {
				years = append(years, c.Year)
			}
			if !reflect.DeepEqual(years, tt.years) || got.Total != tt.total || got.Limit != tt.limit || got.Offset != tt.offset {
				t.Errorf("got years=%v total=%d limit=%d offset=%d, body %s", years, got.Total, got.Limit, got.Offset, rec.Body)
			}
		})
	}
}
