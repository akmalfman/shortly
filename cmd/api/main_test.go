package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
			srv := &Server{store: NewStore()}

			req := httptest.NewRequest("POST", "/api/links", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			srv.createLink(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusCreated {
				var got Link
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatalf("response bukan jsjon Valid: %v", err)
				}
				if len(got.Code) != 7 {
					t.Errorf("panjang code = %d, want 7", len(got.Code))
				}
				if got.TargetURL != "https://go.dev" {
					t.Errorf("target_ur; = %q", got.TargetURL)
				}
			}
		})
	}
}
