package domain

import "errors"

var (
	ErrInvalidInput = errors.New("invalid input") // http: 400
	ErrNotFound     = errors.New("not found")     // http: 404
)
