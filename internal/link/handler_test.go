package link

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestMux merakit service + handler di atas store kosong, supaya
// tiap test mulai dari kondisi bersih.
func newTestMux() (*http.ServeMux, *Service) {
	svc := NewService(NewStore())
	mux := http.NewServeMux()
	NewHandler(svc).Register(mux)
	return mux, svc
}

func TestCreateLink(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"url valid", `{"target_url":"https://go.dev"}`, http.StatusCreated},
		{"scheme javascript ditolak", `{"target_url":"javascript:alert(1)"}`, http.StatusBadRequest},
		{"url kosong ditolak", `{"target_url":""}`, http.StatusBadRequest},
		{"bukan json ditolak", `bukan json`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux, _ := newTestMux()

			req := httptest.NewRequest("POST", "/api/links", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusCreated {
				var got Link
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatalf("response bukan JSON valid: %v", err)
				}
				if len(got.Code) != 7 {
					t.Errorf("panjang code = %d, want 7", len(got.Code))
				}
				if got.TargetURL != "https://go.dev" {
					t.Errorf("target_url = %q", got.TargetURL)
				}
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	mux, svc := newTestMux()

	l, err := svc.Create("https://go.dev")
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/"+l.Code, nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://go.dev" {
		t.Errorf("Location = %q, want https://go.dev", loc)
	}
}

func TestRedirectNotFound(t *testing.T) {
	mux, _ := newTestMux()

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/tidakada", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
