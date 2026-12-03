package link

import (
	"math/rand/v2"
	"net/url"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

type Service struct {
	store *Store
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(targetUrl string) (Link, error) {
	if !validURL(targetUrl) {
		return Link{}, ErrInvalidURL
	}

	l := Link{Code: generateCode(7), TargetURL: targetUrl}
	s.store.Save(l)
	return l, nil
}

func (s *Service) Resolve(code string) (string, error) {
	l, ok := s.store.Get(code)
	if !ok {
		return "", ErrNotFound
	}
	return l.TargetURL, nil
}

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
