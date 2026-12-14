package enrichment

import "errors"

var (
	ErrNotFound     = errors.New("enrichment not found")
	ErrInvalidInput = errors.New("invalid input")
)
