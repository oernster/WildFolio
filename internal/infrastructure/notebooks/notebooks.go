// Package notebooks keeps the handwritten pages of each sighting in a file of
// their own, named by the sighting's ID (FR-064).
package notebooks

import (
	"strconv"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/notebooks"
)

// Folder keeps notebooks in a folder, made with the first of them.
type Folder struct{ in notebooks.Folder }

// In keeps them at path.
func In(path string, log logging.Logger) Folder { return Folder{notebooks.In(path, log)} }

// Read answers the notebook kept, one of no pages when there is none.
func (f Folder) Read(id int) (ink.Book, error) { return f.in.Read(strconv.Itoa(id)) }

// Write keeps b.
func (f Folder) Write(id int, b ink.Book) error { return f.in.Write(strconv.Itoa(id), b) }

// Remove deletes a notebook if there is one.
func (f Folder) Remove(id int) error { return f.in.Remove(strconv.Itoa(id)) }

// Highest is the highest number a file is kept for, one set aside included.
func (f Folder) Highest() (most int) {
	for _, name := range f.in.Names() {
		if id, err := strconv.Atoi(name); err == nil {
			most = max(most, id)
		}
	}
	return most
}
