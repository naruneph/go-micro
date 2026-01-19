package repository

import "errors"

// Repository errors
var (
	ErrNotFound       = errors.New("entity not found")
	ErrDuplicateEmail = errors.New("email already exists")
	ErrInvalidData    = errors.New("invalid data")
)
