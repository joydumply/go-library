package catalog

import "errors"

// ValidationError describes a book field that failed validation.
// AddBook returns one Validation Error per invalid field,
// joined with errors.Join.
type ValidationError struct {
	Field string // name of the invalid field, e.g "Title"
	Msg   string // what is wrong with the field
}

// Error returns the field name followed by the problem,
// e.g. "Title: must no be empty".
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Msg
}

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
