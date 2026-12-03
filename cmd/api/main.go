package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"sync"
)

// Model
type Link struct {
	Code      string `json:"code"`
	TargetURL string `json:"target_url"`
}

// Store
type Store struct {
	mu    sync.RWMutex
	links map[string]Link
}

func NewStore() *Store {
	return &Store{links: make(map[string]Link)}
}

func (s *Store) Save(l Link) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.links[l.Code] = l
}

func (s *Store) Get(code string) (Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.links[code]
	return l, ok
}

// Helper
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func generateCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[rand.IntN(len(alphabet))]
	}
	return string(b)
}

func validURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// Handler
type Server struct {
	store *Store
}

func (s *Server) createLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetURL string `json:"target_url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "body harus JSON valid", http.StatusBadRequest)
		return
	}

	if !validURL(req.TargetURL) {
		http.Error(w, "target_url harus URL http/https yang valid", http.StatusBadRequest)
		return
	}

	link := Link{Code: generateCode(7), TargetURL: req.TargetURL}
	s.store.Save(link)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(link)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	link, ok := s.store.Get(code)
	if !ok {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, link.TargetURL, http.StatusFound)
}

// Main
func main() {
	srv := &Server{store: NewStore()}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "Stranger"
		}
		fmt.Fprintf(w, "Hello, %s!\n", name)
	})
	mux.HandleFunc("POST /api/links", srv.createLink)
	mux.HandleFunc("GET /{code}", srv.redirect)

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
