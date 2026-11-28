// Package apperrors contains sentinel errors shared by all application layers.
package apperrors

import "errors"

var (
	// NotFound is returned when the requested record does not exist.
	ErrNotFound = errors.New("record not found")
	// Forbidden is returned when a user has no access to the record.
	ErrForbidden = errors.New("no access to this entry")
	// Validation is returned when input data is invalid.
	ErrValidation = errors.New("validation error")
)
