package catalog

import (
	"fmt"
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
