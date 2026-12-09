package catalog

import (
	"errors"
	"fmt"
	"time"
	"unicode"
)

// Author describes the author of a book.
type Author struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Country   string `json:"country"`
}

// Book is a library book that can be checked out and returned.
// Use NewBook to create a Book; the zero value is not available for checkout.
type Book struct {
	Author    `json:"author"`
	Title     string `json:"title"`
	ISBN      string `json:"isbn"` // 13 digits, no hyphens
	Year      int    `json:"year"` // publication year
	Notes     string `json:"notes,omitempty"`
	available bool
}

// NewBook returns a book that is available for checkout.
func NewBook(title, isbn string, year int, author Author) *Book {
	return &Book{
		Author:    author,
		Title:     title,
		ISBN:      isbn,
		Year:      year,
		available: true,
		Notes:     "",
	}
}

// IsAvailable reports whether the book can be checked out.
func (b *Book) IsAvailable() bool {
	return b.available
}

// CheckOut marks the book as borrowed.
// It returns an ErrNotAvailable if the book is already checked out.
func (b *Book) CheckOut() error {
	if !b.available {
		return ErrNotAvailable
	}
	b.available = false
	return nil
}

// Return marks the book as available again.
// Returns an ErrNotBorrowed if the book is already available.
func (b *Book) Return() error {
	if b.available {
		return ErrNotBorrowed
	}
	b.available = true
	return nil
}

// PrintStatus prints whether the book is available.
func (b *Book) PrintStatus() {
	if b.IsAvailable() {
		fmt.Printf("%q is available\n", b.Title)
		return
	}
	fmt.Printf("%q is not available\n", b.Title)
}

// Describe returns a one-line description of the book,
// including its availability.
func (b *Book) Describe() string {
	status := "not available"
	if b.IsAvailable() {
		status = "available"
	}
	return fmt.Sprintf("Book: %q by %s %s (%d), %s", b.Title, b.FirstName, b.LastName, b.Year, status)
}

// AgeCategory returns the book's age category:
// "classic" (before 1950), "modern" (before 2000) or "contemporary".
func (b *Book) AgeCategory() string {
	year := b.Year
	switch {
	case year < 1950:
		return "classic"
	case year < 2000:
		return "modern"
	default:
		return "contemporary"
	}
}

// isValidISBN checks ISBN validation return true if does and false if doesn't
func isValidISBN(s string) bool {
	if len(s) != 13 {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// validate checks the book fields and returns all errors found,
// joined into a single error, or nil if the book is valid.
func validate(b *Book) error {
	var errs []error

	if b.Title == "" {
		errs = append(errs, &ValidationError{Field: "Title", Msg: "must not be empty"})
	}

	if b.Year > time.Now().Year() {
		errs = append(errs, &ValidationError{Field: "Year", Msg: "must not be in the future"})
	}

	if !isValidISBN(b.ISBN) {
		errs = append(errs, &ValidationError{Field: "ISBN", Msg: "must be 13 digits"})
	}

	return errors.Join(errs...)

	// * nil-pointer panic error e.g

	// var ve *ValidationError
	// if len(errs) > 0 {
	// 	return errors.Join(errs...)
	// }
	// return ve
}
