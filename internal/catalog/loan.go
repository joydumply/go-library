package catalog

import (
	"time"

	"github.com/google/uuid"
)

// Loan records that a book was checked out to a reader.
type Loan struct {
	ID         uuid.UUID // unique loan identifier
	ISBN       string    // borrowed book
	Reader     string    // Reader's name
	BorrowedAt time.Time
}

func NewLoan(isbn, reader string) *Loan {
	return &Loan{
		ID:         uuid.New(),
		ISBN:       isbn,
		Reader:     reader,
		BorrowedAt: time.Now(),
	}
}
