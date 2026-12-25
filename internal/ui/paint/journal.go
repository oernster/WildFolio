package paint

import (
	"image"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
)

const (
	journalTitle = "Journal"
	addLabel     = "Add"
	copyLabel    = "Save a copy"
	saveLabel    = "Save"
	removeLabel  = "Remove"
	doneLabel    = "Done"
	addWidth     = 200
	copyWidth    = 400
	buttonApart  = 20
)

// Journal draws a page of the journal (FR-034). note, when there is one, takes
// the place of its summary.
func (p *Painter) Journal(j application.Journal, page int, note string) Drawn {
	s := p.sheet()
	add := s.g.HeadButton(addWidth)
	copies := add.Add(image.Pt(-copyWidth-buttonApart, 0))
	copies.Max.X = copies.Min.X + copyWidth
	s.head(journalTitle, "", copies.Min.X)
	s.button(add, addLabel, true, Add, 0)
	if len(j.Rows) > 0 {
		s.button(copies, copyLabel, false, Copy, 0)
	}
	at := image.Pt(layout.Margin, layout.SummaryY)
	if note == "" {
		note = j.Note
	}
	if note != "" {
		s.warn(note, at, s.g.Room(), 1)
	} else {
		s.line(j.Summary, at, s.g.Room(), layout.ReadPx, canvas.Sans)
	}
	if len(j.Rows) == 0 {
		s.line(application.EmptyJournal, at.Add(image.Pt(0, 2*layout.Step)), s.g.Room(), layout.ReadPx, canvas.Sans)
	}
	page, pages := held(page, len(j.Rows), len(s.g.Entries))
	from, to := screens.OnPage(len(j.Rows), len(s.g.Entries), page)
	for i, row := range j.Rows[from:to] {
		s.entry(s.g.Entries[i], row, from+i)
	}
	s.pageBar(page, pages, screens.BackLabel)
	return s.done(layout.NavJournal, "")
}

// entry draws a sighting in a row.
func (s *sheet) entry(r image.Rectangle, row application.JournalRow, at int) {
	const signSide, textX, titleY, underY = 100, 130, 58, 118
	if row.Known {
		s.sign(row.Group, screens.Rect(r.Min.X, r.Min.Y+(r.Dy()-signSide)/2, signSide, signSide))
	}
	s.line(row.Title, r.Min.Add(image.Pt(textX, titleY)), r.Dx()-textX, layout.HeadPx, canvas.SerifBold)
	s.line(row.Under, r.Min.Add(image.Pt(textX, underY)), r.Dx()-textX, layout.ReadPx, canvas.Sans)
	s.underline(r)
	s.spot(r, Entry, at)
}

// The controls of a sighting's date and count.
var (
	dateParts = []struct {
		label string
		act   Act
	}{{"Day", Day}, {"Month", MonthOn}, {"Year", YearOn}}
	countSteps = []int{-100, -10, -1, 1, 10, 100}
)

// Sighting draws a sighting to be changed (FR-030 to FR-033, FR-036). note is
// what the reader is told.
func (p *Painter) Sighting(title, note string, sighting domain.Sighting) Drawn {
	const (
		chooseLabel = "Choose the species"
		typePlace   = "Type a place"
		typeNote    = "Type a note"
		writeLabel  = "Write with the pen"
		long        = 640
		short       = 300
	)
	s := p.sheet()
	s.head(title, "", s.g.Right())

	s.buttons(s.field(layout.FieldName, "Species", application.NameOf(sighting)), long, choice{chooseLabel, false, Name, 0})
	date := s.field(layout.FieldDate, "Date", sighting.Date.Format(application.LongDate))
	s.steppers(date)
	var steps []choice
	for _, by := range countSteps {
		label := "+" + strconv.Itoa(by)
		if by < 0 {
			label = "\u2212" + strconv.Itoa(-by)
		}
		steps = append(steps, choice{label, false, Count, by})
	}
	const step = 200
	s.buttons(s.field(layout.FieldCount, "Number seen", strconv.Itoa(sighting.Count)), step, steps...)
	s.buttons(s.field(layout.FieldSure, "Are you sure of the species?", ""), short,
		choice{application.Sure, sighting.Sure, Certain, 0}, choice{application.NotSure, !sighting.Sure, Unsure, 0})
	s.buttons(s.field(layout.FieldPlace, application.PlaceField, sighting.Place), long, choice{typePlace, false, Place, 0})
	s.buttons(s.field(layout.FieldNote, application.NoteField, sighting.Note), long, choice{typeNote, false, Note, 0}, choice{writeLabel, true, Write, 0})

	last := s.g.Fields[layout.FieldSave]
	if note != "" {
		s.warn(note, last.Min.Add(image.Pt(0, layout.HeadPx)), last.Dx(), 1)
	}
	end := []choice{{saveLabel, true, Save, 0}, {screens.BackLabel, false, Back, 0}}
	if sighting.ID != 0 {
		end = append(end, choice{removeLabel, false, Remove, 0})
	}
	s.buttons(under(last), short, end...)
	return s.done(layout.NavJournal, "")
}

const (
	fieldLine = 74 // from a part's top to its controls
	fieldTall = 88
)

// under is where the controls of a part in r go.
func under(r image.Rectangle) image.Rectangle {
	return screens.Rect(r.Min.X, r.Min.Y+fieldLine, r.Dx(), fieldTall)
}

// field draws a part of a sighting: what it is, then its value. It answers the
// row for its controls.
func (s *sheet) field(i int, label, value string) image.Rectangle {
	const apart = 24
	r := s.g.Fields[i]
	at := r.Min.Add(image.Pt(0, layout.HeadPx))
	at.X = s.line(label, at, r.Dx(), layout.ReadPx, canvas.SansBold) + apart
	s.line(value, at, r.Max.X-at.X, layout.ReadPx, canvas.Sans)
	return under(r)
}

// choice is a button of a part.
type choice struct {
	label string
	on    bool
	act   Act
	at    int
}

// buttons draws choices w wide from the left of r.
func (s *sheet) buttons(r image.Rectangle, w int, of ...choice) {
	for i, c := range of {
		s.button(screens.Rect(r.Min.X+i*(w+buttonApart), r.Min.Y, w, r.Dy()), c.label, c.on, c.act, c.at)
	}
}

// steppers draws the arrows that move a date on by a day, a month or a year.
func (s *sheet) steppers(r image.Rectangle) {
	const name, step = 220, 510
	for i, part := range dateParts {
		back := screens.Rect(r.Min.X+i*step, r.Min.Y, r.Dy(), r.Dy())
		s.arrow(back, -1, true, part.act, -1)
		s.Text(part.label, back.Max.X+name/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx), layout.ReadPx, false, theme.Black, canvas.Middle)
		s.arrow(back.Add(image.Pt(r.Dy()+name, 0)), 1, true, part.act, 1)
	}
}

// Writing draws a place or a note being written over the keyboard (FR-032).
func (p *Painter) Writing(title, written string) Drawn {
	const pad, cursor = 28, "_"
	s := p.sheet()
	s.head(title, "", s.g.Right())
	page := s.g.Page
	screens.Boxed(s.Canvas, page, screens.ButtonEdge)
	at := page.Min.Add(image.Pt(pad, pad+layout.ReadPx))
	s.block(written+cursor, at, page.Dx()-pad-pad, layout.Step, (page.Dy()-pad-pad)/layout.Step, layout.ReadPx, canvas.Sans)
	s.board(s.g.Letters)
	s.pageBar(0, 1, doneLabel)
	return s.done(layout.NavJournal, "")
}
