package application

import (
	"fmt"
	"slices"
	"strconv"

	"remarkablepro-common/domain/letters"

	"wildfolio/internal/domain"
)

// What the journal says.
const (
	NoteSaved     = "Saved in the journal."
	NoteRemoved   = "Removed from the journal."
	NoteFuture    = "Not saved: that date is later than today."
	NoteNotKept   = "Not saved: it could not be written."
	NoteNotRead   = "The old journal is unreadable; it is kept."
	NoteCopied    = "A copy is at %s"
	NoteNotCopied = "The copy could not be written."
	EmptyJournal  = "Nothing is in the journal yet."

	NotNamed = "Not named"
	Sure     = "Sure"
	NotSure  = "Not sure"

	ByHand     = "written by hand" // of a field, in a copy
	seenForm   = ", %d seen"
	notSure    = ", not sure"
	speciesOne = "1 species named"
	speciesAll = "%d species named"
	removeForm = "Remove %s, %s?"
)

// FieldNames are what the fields of a sighting are called; NoteField is its note.
var FieldNames = [domain.Fields]string{domain.CountField: "Number seen", domain.PlaceField: "Place"}

const NoteField = "Note"

// Sightings are the journal as it is kept.
type Sightings = []domain.Sighting

// JournalRow is a line of the journal.
type JournalRow struct {
	domain.Sighting
	Title, Under string
	// Group has the sign shown; Known is false when the guide does not hold
	// the species.
	Group domain.Group
	Known bool
}

// Journal is the journal's page (FR-034).
type Journal struct {
	Summary string
	Rows    []JournalRow
	Note    string
}

// NameOf is what a sighting is called (FR-031, FR-039).
func NameOf(s domain.Sighting) string {
	if !s.Named() {
		return NotNamed
	}
	return s.Name
}

// Journal is the sightings, the latest first.
func (d *Desk) Journal() Journal {
	n := domain.SpeciesSeen(d.sightings)
	j := Journal{Summary: fmt.Sprintf(speciesAll, n)}
	if n == 1 {
		j.Summary = speciesOne
	}
	if d.lost {
		j.Note = NoteNotRead
	}
	for _, s := range d.sightings {
		row := JournalRow{Sighting: s, Title: NameOf(s), Under: s.Date.Format(LongDate)}
		if s.Count > 0 {
			row.Under += fmt.Sprintf(seenForm, s.Count)
		}
		if !s.Sure {
			row.Under += notSure
		}
		if i, ok := d.Guide.ByKey(s.Key); ok {
			row.Group, row.Known = d.Guide.Species[i].Group, true
		}
		j.Rows = append(j.Rows, row)
	}
	return j
}

// NewSighting is one of today to be saved, of species i or of none when it is
// negative (FR-030, FR-031).
func (d *Desk) NewSighting(i int) domain.Sighting {
	s := domain.Sighting{Date: d.Today(), Count: 1, Sure: true}
	if i >= 0 {
		s = s.Of(d.Guide.Species[i])
	}
	return s
}

// Save keeps a sighting, a new one when its ID is 0; when it cannot the
// journal stays as it was. It answers what to tell the reader (FR-033, FR-037).
func (d *Desk) Save(s domain.Sighting) (note string, saved bool) {
	_, note, saved = d.Kept(s)
	return note, saved
}

// Kept is Save answering the sighting as it was kept. A new one never takes
// the number of a notebook left by another.
func (d *Desk) Kept(s domain.Sighting) (kept domain.Sighting, note string, saved bool) {
	if s.Date.After(d.Today()) {
		return s, NoteFuture, false
	}
	all := slices.Clone(d.sightings)
	if s.ID == 0 {
		s.ID = d.ports.Notebooks.Highest()
		for _, o := range all {
			s.ID = max(s.ID, o.ID)
		}
		s.ID++
		all = append(all, s)
	} else {
		all[d.place(s.ID)] = s
	}
	note, saved = d.keep(all, NoteSaved)
	return s, note, saved
}

func (d *Desk) place(id int) int {
	return slices.IndexFunc(d.sightings, func(s domain.Sighting) bool { return s.ID == id })
}

// RemoveQuestion names a sighting and asks (FR-036).
func RemoveQuestion(s domain.Sighting) string {
	return fmt.Sprintf(removeForm, NameOf(s), s.Date.Format(LongDate))
}

// Remove takes a sighting out with its notebook.
func (d *Desk) Remove(s domain.Sighting) (note string, removed bool) {
	i := d.place(s.ID)
	note, removed = d.keep(slices.Delete(slices.Clone(d.sightings), i, i+1), NoteRemoved)
	if removed {
		if err := d.ports.Notebooks.Remove(s.ID); err != nil {
			d.ports.Log.Printf("removing a notebook: %v", err)
		}
	}
	return note, removed
}

func (d *Desk) keep(all []domain.Sighting, note string) (string, bool) {
	domain.LatestFirst(all)
	if err := d.ports.Journal.Write(all); err != nil {
		d.ports.Log.Printf("saving the journal: %v", err)
		return NoteNotKept, false
	}
	d.sightings, d.lost = all, false
	return note, true
}

// dateColumn is how a date is written in a copy, which sorts as it reads.
const dateColumn = "2006-01-02"

// Copy writes the journal as a table and answers what to tell the reader.
// Places are in it only when asked for (FR-038).
func (d *Desk) Copy(withPlaces bool) (note string) {
	head := []string{"date", "name", "scientific name", "GBIF key", "count", "certainty", "note"}
	if withPlaces {
		head = append(head, "place")
	}
	rows := [][]string{head}
	for _, s := range d.sightings {
		key, certainty := "", NotSure
		if s.Named() {
			key = strconv.Itoa(s.Key)
		}
		if s.Sure {
			certainty = Sure
		}
		row := []string{s.Date.Format(dateColumn), NameOf(s), s.Scientific, key, told(s, domain.CountField), certainty, s.Note}
		if withPlaces {
			row = append(row, told(s, domain.PlaceField))
		}
		rows = append(rows, row)
	}
	path, err := d.ports.Copier.Copy(rows)
	if err != nil {
		d.ports.Log.Printf("copying the journal: %v", err)
		return NoteNotCopied
	}
	return fmt.Sprintf(NoteCopied, path)
}

// told is a field of a sighting in a copy, which holds no ink.
func told(s domain.Sighting, f domain.Field) string {
	if len(s.Ink[f]) > 0 {
		return ByHand
	}
	return s.Typed(f)
}

// Counted is the number seen once a key has been tapped: digits from 1 to the
// most it may be.
func Counted(text, types string, deletes bool) string {
	next := letters.Entered(text, types, deletes, len(strconv.Itoa(domain.MostCount)))
	if n, err := strconv.Atoi(next); next != "" && (err != nil || n == 0) {
		return text
	}
	return next
}

// mostSought is how many letters the search takes: as many as fit its box.
const mostSought = 22

// Sought is the search's letters once a key has been tapped (FR-018).
func Sought(typed, types string, deletes bool) string {
	return letters.Entered(typed, types, deletes, mostSought)
}

// Written is a place or a note once a key has been tapped (FR-032). It starts
// with a capital.
func Written(text, types string, deletes bool) string {
	if text == "" {
		types = Capital(types)
	}
	return letters.Entered(text, types, deletes, domain.MostWritten)
}
