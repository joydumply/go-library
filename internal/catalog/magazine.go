package catalog

import (
	"fmt"
)

// Magazine is a periodical issue in the catalog.
// Magazines are reference-only and cannot be checked out.
type Magazine struct {
	Title       string `json:"title"`
	IssueNumber int    `json:"issueNumber"`
	available   bool
}

// NewMagazine returns a magazine issue that is on the shelf.
func NewMagazine(title string, issueNumber int) *Magazine {
	return &Magazine{
		Title:       title,
		IssueNumber: issueNumber,
		available:   true,
	}
}

// IsAvailable reports whether the issue is on the shelf.
func (m *Magazine) IsAvailable() bool {
	return m.available
}

// Describe returns a one-line description of the magazine,
// including its availability.
func (m *Magazine) Describe() string {
	status := "not available"
	if m.IsAvailable() {
		status = "available"
	}
	return fmt.Sprintf("Magazine: %q #%d, %s", m.Title, m.IssueNumber, status)
}
