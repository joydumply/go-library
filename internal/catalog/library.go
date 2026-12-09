package catalog

import (
	"fmt"
	"slices"
	"strings"
)

// Library stores books and manages their checkout.
type Library struct {
	books map[string]*Book
	loans map[string]*Loan
}

// New returns an empty library.
func New() *Library {
	return &Library{
		books: make(map[string]*Book),
		loans: make(map[string]*Loan),
	}
}

// AddBook validates the book and adds it to the library.
// It returns the validation errors joined together if the book is invalid.
// A book with the same ISBN replaces the existing one.
func (l *Library) AddBook(b *Book) error {
	if err := validate(b); err != nil {
		return fmt.Errorf("add book %q: %w", b.Title, err)
	}
	l.books[b.ISBN] = b
	return nil
}

// Stats returns the total number of books in the library
// and how many of them are available for checkout.
func (l *Library) Stats() (total, available int) {
	total = len(l.books)
	for _, b := range l.books {
		if b.IsAvailable() {
			available++
		}
	}

	return total, available
}

// CountByDecade returns the number of books per decade,
// keyed by the first year of the decade (e.g. 1960).
func (l *Library) CountByDecade() map[int]int {
	m := make(map[int]int)

	for _, b := range l.books {
		d := b.Year / 10 * 10
		m[d]++
	}

	return m
}

// Find returns the book with the given ISBN.
// The second result reports whether the book was found.
func (l *Library) Find(isbn string) (*Book, bool) {
	b, ok := l.books[isbn]
	return b, ok
}

// Books returns all books in the library in alphabetical order.
func (l *Library) Books() []*Book {
	out := make([]*Book, 0, len(l.books))
	for _, b := range l.books {
		out = append(out, b)
	}

	slices.SortFunc(out, func(a, b *Book) int {
		return strings.Compare(a.Title, b.Title)
	})

	return out
}

// Borrow checks out the book with the given ISBN to reader.
// It returns ErrNotFound if there is no such book
// and ErrNotAvailable if the book is already checked out.
func (l *Library) Borrow(isbn, reader string) error {
	b, ok := l.Find(isbn)
	if !ok {
		return fmt.Errorf("borrow book %s: %w", isbn, ErrNotFound)
	}
	if err := b.CheckOut(); err != nil {
		return fmt.Errorf("borrow book %s: %w", isbn, err)
	}

	l.loans[isbn] = NewLoan(isbn, reader)

	return nil
}

// Return returns the book with ISBN to the library.
// Returns ErrNotFound if there is no such a book
// and ErrNotBorrowed if the book is already available
func (l *Library) Return(isbn string) error {
	b, ok := l.Find(isbn)
	if !ok {
		return fmt.Errorf("return book %s: %w", isbn, ErrNotFound)
	}
	if err := b.Return(); err != nil {
		return fmt.Errorf("return book %s: %w", isbn, err)
	}

	delete(l.loans, isbn)

	return nil
}
