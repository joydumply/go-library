// Package catalog stores library books and magazines
// and manages borrowing.
package catalog

import "fmt"

// Item is anything that can be listed in the catalog.
type Item interface {
	// Describe returns a one-line description for display.
	Describe() string
}

// Borrowable is anything that can be checked out and returned.
type Borrowable interface {
	// CheckOut marks the item as borrowed.
	// It returns an error if the item is already checked out.
	CheckOut() error
	Return()
}

// Note: Magazine doesn't satisfy LibraryItem (no CheckOut/Return).
// Book (value) does not either: its methods use a pointer receiver.
// Only *Book satisfies it.

// LibraryItem is a catalog item that can be borrowed.
type LibraryItem interface {
	Item
	Borrowable
}

// PrintCatalog prints the description of each item on its own line.
func PrintCatalog(items []Item) {
	for _, v := range items {
		fmt.Println(v.Describe())
	}
}

// Kind reports whether x is a book, a magazine or an unknown item.
func Kind(x any) string {
	switch x.(type) {
	case Book, *Book:
		return "it's a book"
	case Magazine, *Magazine:
		return "it's a magazine"
	default:
		return "unknown item"
	}
}
