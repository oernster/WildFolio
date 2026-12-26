// Package journal keeps the sightings with what was written on them by hand, in
// one file (FR-032, FR-069).
package journal

import (
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/infrastructure/strokes"

	"wildfolio/internal/domain"
)

// format versions the file. One kept before sightings had ink reads as having
// none.
const format = 1

// File is the journal's file.
type File struct{ kept statefile.File[[]entry] }

// At keeps the journal at path.
func At(path string) File { return File{statefile.New[[]entry](path, format)} }

// entry is a sighting as the file has it: Ink stands in place of the sighting's
// own.
type entry struct {
	domain.Sighting
	Ink [domain.Fields]strokes.Strokes `json:",omitzero"`
}

// Read answers the sightings kept, none when there is no file. A file that
// cannot be read is moved aside.
func (f File) Read() ([]domain.Sighting, error) {
	kept, err := f.kept.Read()
	var all []domain.Sighting
	for _, e := range kept {
		for i, ink := range e.Ink {
			e.Sighting.Ink[i] = ink
		}
		all = append(all, e.Sighting)
	}
	return all, err
}

// Write keeps all.
func (f File) Write(all []domain.Sighting) error {
	var kept []entry
	for _, s := range all {
		e := entry{Sighting: s}
		for i, ink := range s.Ink {
			e.Ink[i] = ink
		}
		kept = append(kept, e)
	}
	return f.kept.Write(kept)
}
