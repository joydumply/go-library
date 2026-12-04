package catalog

import (
	"slices"
	"strings"
)

// Library stores books and manages their checkout.
type Library struct {
	books map[string]*Book
}

// New returns an empty library.
func New() *Library {
	return &Library{
		books: make(map[string]*Book),
	}
}

// Add adds a book to the library.
// A book with the same ISBN replaces the existing one.
func (l *Library) Add(b *Book) {
	l.books[b.ISBN] = b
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
