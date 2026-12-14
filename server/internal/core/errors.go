package core

import "errors"

var (
	ErrOutOfRange   = errors.New("cell out of range")
	ErrInvalidDigit = errors.New("invalid digit")
	ErrBadLength    = errors.New("puzzle has wrong length")
	ErrBadCharacter = errors.New("puzzle has invalid character")
)
