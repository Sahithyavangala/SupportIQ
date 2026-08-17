package tickets

import "errors"

var (
	ErrNotFound     = errors.New("ticket not found")
	ErrInvalidInput = errors.New("invalid ticket input")
)
