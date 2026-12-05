package catalog

import "errors"

// Sentinel errors returned by Library and Book methods.
// Callers should check them with errors.Is.
var (
	// ErrNotFound is returned when no book has the given ISBN.
	ErrNotFound = errors.New("book is not found")

	// ErrNotAvailable is returned when a book is already checked out.
	ErrNotAvailable = errors.New("book is not available")

	// ErrNotBorrowed is returned when returning a book that is not checked out.
	ErrNotBorrowed = errors.New("book is not borrowed")
)
