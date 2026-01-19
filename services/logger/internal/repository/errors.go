package repository

import "errors"

var (
	// ErrNotFound is returned when a log entry does not exist.
	ErrNotFound = errors.New("log entry not found")

	// ErrInvalidData is returned when log data is malformed.
	ErrInvalidData = errors.New("invalid log data")

	// ErrDuplicate is returned when attempting to insert a duplicate entry.
	ErrDuplicate = errors.New("duplicate log entry")
)
