package application

import (
	"fmt"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"

	"wildfolio/internal/domain"
)

// Notebooks keeps the notebook of each sighting by the sighting's ID. Read
// answers one with no pages when none is kept; Write may be called beside the
// rest. Highest is the highest ID a notebook has been kept for.
type Notebooks interface {
	Read(id int) (ink.Book, error)
	Write(id int, b ink.Book) error
	Remove(id int) error
	Highest() int
}

const (
	titleForm   = "%s, %s"
	withOne     = "Remove it with its written page"
	withSeveral = "Remove it with its %d written pages"
)

// Write opens the notebook of a sighting, saving a sighting that is new
// first; n is nil when that fails and note says why (FR-050).
func (d *Desk) Write(s domain.Sighting) (kept domain.Sighting, n *notebook.Notebook, note string) {
	if s.ID == 0 {
		saved, note, ok := d.Kept(s)
		if !ok {
			return s, nil, note
		}
		s = saved
	}
	books := d.ports.Notebooks
	return s, d.kit.Open(fmt.Sprintf(titleForm, NameOf(s), s.Date.Format(LongDate)), notebook.Place{
		Read:  func() (ink.Book, error) { return books.Read(s.ID) },
		Write: func(b ink.Book) error { return books.Write(s.ID, b) },
	}), ""
}

// Jot opens a field of a sighting to be written in by hand (FR-069). It is kept
// with the sighting rather than saved by itself.
func (d *Desk) Jot(s domain.Sighting, f domain.Field) *notebook.Notebook { return d.kit.Jot(s.Ink[f]) }

// RemoveLabel is the button that removes a sighting, saying what goes with it
// (FR-066).
func (d *Desk) RemoveLabel(s domain.Sighting) string {
	b, err := d.ports.Notebooks.Read(s.ID)
	if err != nil {
		d.ports.Log.Printf("reading a notebook: %v", err)
	}
	switch n := b.Written(); n {
	case 0:
		return RemoveYes
	case 1:
		return withOne
	default:
		return fmt.Sprintf(withSeveral, n)
	}
}
