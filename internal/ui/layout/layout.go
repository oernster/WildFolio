// Package layout is where everything sits on the guide's screens, in pixels, in
// each layout: the places of the six mock-ups and of the lists, the journal and
// the keyboard drawn to match them. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"wildfolio/internal/domain"
)

// The corner menu's buttons, top to bottom (FR-041).
const (
	MenuAbout = iota
	MenuLicence
	MenuClose
	MenuBack
	MenuButtons
)

// The controls along the foot, left to right (FR-040).
const (
	NavHome = iota
	NavFind
	NavIdentify
	NavHabitats
	NavJournal
	NavControls
)

// Margin is the empty edge at each side of every screen.
const Margin = 40

// Type sizes in pixels (NFR-LEGIBLE-001): only credits, months' initials and
// the notes under a year are smaller than ReadPx.
const (
	ReadPx    = 52
	HeadPx    = 56
	LeadPx    = 68
	TitlePx   = 88
	AppPx     = 130
	InitialPx = 36
	CreditPx  = 30
)

// Step is from one line of ReadPx to the next; Close where room is short.
const (
	Step  = 62
	Close = 58
)

// The head of every screen but the front page: a group's sign, a title and a
// rule beneath them.
const (
	SignSide  = 90
	SignTop   = 30
	SignRoom  = 114 // from the margin to a title after a sign
	TitleY    = 98
	HeadRule  = 142
	BodyTop   = 160
	headButH  = 88
	headButY  = 32
	backWidth = 220
	// OtherWidth is the width of the button beside a question's title.
	OtherWidth = 450
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout. The embedded one is the shared screens'; Reader the
// shared story page as the article and the lists use it.
type Geometry struct {
	screens.Geometry
	Reader screens.Geometry

	NavRule, NavY, CreditY int
	MenuControl            image.Rectangle

	Front    Front
	Species  Species
	Identify Identify

	// Months are the cells of the year; Tiles those of a group or a habitat
	// to choose.
	Months, Tiles []image.Rectangle
	// Rows are a list's; Found the search's over its Keys.
	Rows, Found []image.Rectangle
	Typed       image.Rectangle
	Keys        []keys.Key
	// Entries are the journal's rows; Fields those of a sighting.
	Entries, Fields []image.Rectangle
	// Page is where a place or a note is written, over its Letters.
	Page    image.Rectangle
	Letters []keys.Key

	Notebook Notebook
}

// Right is the edge everything ends at.
func (g Geometry) Right() int { return g.Width - Margin }

// Room is the width between the margins.
func (g Geometry) Room() int { return g.Width - Margin - Margin }

// HeadButton is a button w wide at the right of the head.
func (g Geometry) HeadButton(w int) image.Rectangle { return rect(g.Right()-w, headButY, w, headButH) }

// Back is the way back from a page with none along its foot.
func (g Geometry) Back() image.Rectangle { return g.HeadButton(backWidth) }

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

const (
	footTop  = 120 // from the frame's foot to the controls
	ruleUp   = 6
	creditUp = 16
	menuBars = 64
	barUp    = 130 // from the rule over the controls up to the buttons that turn pages
	gap      = 20
)

// base fills in what both layouts share.
func base(l surface.Layout) Geometry {
	g := Geometry{Geometry: screens.For(l, MenuButtons)}
	g.NavY = g.Height - footTop
	g.NavRule, g.CreditY = g.NavY-ruleUp, g.Height-creditUp
	g.MenuControl = rect(g.Right()-menuBars, g.NavY, menuBars, screens.FootHeight)
	g.Reader = g.Paged(Margin, g.NavRule-barUp, 0)
	g.lists()
	g.notebook()
	return g
}

const (
	rowHeight   = 190
	entryHeight = 140
	typedHeight = 110
	keysDrop    = 24
)

// lists places the rows of every list and the two keyboards.
func (g *Geometry) lists() {
	foot := g.Reader.StoryBack.Min.Y
	g.Rows = g.rows(BodyTop, foot-gap, rowHeight)
	g.Entries = g.rows(JournalTop, foot-gap, entryHeight)

	at := func(rows []string) []keys.Key {
		return keys.Board(image.Pt(Margin, foot-keysDrop-keys.Tall(rows)), g.Room(), rows)
	}
	g.Keys, g.Letters = at(keys.Letters), at(keys.Writing)
	g.Typed = rect(Margin, BodyTop, g.Room(), typedHeight)
	g.Found = g.rows(g.Typed.Max.Y+gap, g.Keys[0].Box.Min.Y-gap, rowHeight)
	g.Page = image.Rect(Margin, BodyTop, g.Right(), g.Letters[0].Box.Min.Y-keysDrop)
}

// The journal's head: its summary, else a note, over its rows.
const (
	SummaryY   = 212
	JournalTop = 244
)

func (g *Geometry) rows(top, foot, height int) (out []image.Rectangle) {
	for y := top; y+height <= foot; y += height {
		out = append(out, rect(Margin, y, g.Room(), height))
	}
	return out
}

// grid is cells filling the body, across in a row.
func (g *Geometry) grid(n, across int) (out []image.Rectangle) {
	down := (n + across - 1) / across
	w := (g.Room() - (across-1)*gap) / across
	h := (g.NavRule - gap - BodyTop - (down-1)*gap) / down
	for i := range n {
		out = append(out, rect(Margin+i%across*(w+gap), BodyTop+i/across*(h+gap), w, h))
	}
	return out
}

// The parts of a sighting, top to bottom (FR-032).
const (
	FieldName = iota
	FieldDate
	FieldCount
	FieldSure
	FieldPlace
	FieldNote
	FieldSave
	SightingFields
)

// fields places the parts of a sighting.
func (g *Geometry) fields() {
	g.Fields = g.grid(SightingFields, 1)
}

// Year is where a species' year is drawn: its bars in Bars, months' initials
// under them. Bloom and Leaf are the rows of a plant, whose labels take
// PlantLabel at the left; none for a species that is not one.
type Year struct {
	Bars        image.Rectangle
	Bloom, Leaf image.Rectangle
	Label       int // the x of the labels
}

const (
	// InitialDrop is from the foot of the bars to the initials' baseline.
	InitialDrop = 40
	PlantLabel  = 230

	plantRow     = 48
	plantRowStep = 58
	plantRowDrop = 54
)

// Plant is y with room for a plant's two rows beneath and labels beside it.
func (y Year) Plant() Year {
	r := y.Bars
	r.Max.Y -= plantRowDrop + plantRowStep + plantRow - InitialDrop
	y.Label = r.Min.X
	r.Min.X += PlantLabel
	y.Bars = r
	y.Bloom = rect(r.Min.X, r.Max.Y+plantRowDrop, r.Dx(), plantRow)
	y.Leaf = y.Bloom.Add(image.Pt(0, plantRowStep))
	return y
}

// Month is the place of month m in a row r of twelve.
func Month(r image.Rectangle, m domain.Month) image.Rectangle {
	x := func(i int) int { return r.Min.X + i*r.Dx()/domain.Year }
	return image.Rect(x(int(m)), r.Min.Y, x(int(m)+1), r.Max.Y)
}
