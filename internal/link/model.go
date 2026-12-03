package link

import "errors"

type Link struct {
	Code      string `json:"code"`
	TargetURL string `json:"target_url"`
}

var (
	ErrInvalidURL = errors.New("target_url harus URL http/https yang valid")
	ErrNotFound   = errors.New("link tidak ditemukan")
)
