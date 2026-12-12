// Package errors defines domain errors shared by the domain, application and
// infrastructure layers. Presentation layers translate these into user-facing
// messages; internal details never leak to visitors.
package errors

import (
	"errors"
	"fmt"
)

var (
	// ErrNotFound is returned when an aggregate cannot be found.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned when a uniqueness constraint would be violated.
	ErrConflict = errors.New("conflict")
	// ErrInvalid is returned for invalid input or broken invariants.
	ErrInvalid = errors.New("invalid")
	// ErrUnauthorized is returned when authentication or authorization fails.
	ErrUnauthorized = errors.New("unauthorized")
)

// ValidationError describes a single rejected field. Field is a stable,
// machine-readable identifier; Message is safe to show to an end user.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func (e *ValidationError) Unwrap() error { return ErrInvalid }

// NewValidationError builds a *ValidationError.
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{Field: field, Message: message}
}

// IsValidation reports whether err is or wraps a *ValidationError.
func IsValidation(err error) bool {
	var target *ValidationError
	return errors.As(err, &target)
}
