// Package layout is where everything sits on the guide's screens, in pixels, in
// each layout: the places of the six mock-ups and of the lists, the journal and
// the keyboard drawn to match them. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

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
	Where    Where

	// Months are the cells of the year; Groups and Habitats those to choose
	// from.
	Months, Groups, Habitats []image.Rectangle
	// Rows are a list's; Found the search's over its Keys.
	Rows, Found []image.Rectangle
	Typed       image.Rectangle
	Keys        []keys.Key
	// Entries are the journal's rows; Fields those of a sighting, with Boxes
	// to write in.
	Entries, Fields []image.Rectangle
	Boxes           [domain.Fields]writing.Box
	// Page is where a place or a note is typed, over its Letters; a number has
	// Digits in their place.
	Page            image.Rectangle
	Letters, Digits []keys.Key

	Notebook writing.Geometry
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
	g.Notebook = writing.For(g.Geometry, g.MenuControl)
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
	for _, k := range keys.Board(g.Letters[0].Box.Min, g.Room(), []string{"1234567890", ""}) {
		if k.Does != keys.Space {
			g.Digits = append(g.Digits, k)
		}
	}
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

// The parts of a sighting that are not written by hand (FR-032).
const (
	FieldName = iota
	FieldDate
	FieldSure
	FieldNote
	FieldSave
	SightingFields
)

// The size of the boxes of the fields written by hand in their own units, the same both ways
// up so that what is written in one fits the other.
var boxWide = [domain.Fields]int{domain.CountField: 800, domain.PlaceField: 1250}

const boxTall = 250

// Whole is all of a field's box in its own units.
func Whole(f domain.Field) ink.Box { return ink.Box{X1: float64(boxWide[f]), Y1: boxTall} }

// boxLook is how what is in them is drawn.
var boxLook = writing.BoxLook{Px: ReadPx, Step: Step, Most: 3, Inside: 24, Rule: 50, Over: 12}

func (g *Geometry) box(f domain.Field, x, y, w int) (foot int) {
	const under, typeWide, clearWide, labelDrop = 12, 170, 190, 64
	b := &g.Boxes[f]
	b.Clear = rect(x+w-clearWide, y, clearWide, headButH)
	b.Type = rect(b.Clear.Min.X-gap-typeWide, y, typeWide, headButH)
	b.Label = image.Pt(x, y+labelDrop)
	b.Area = rect(x, y+headButH+under, w, w*boxTall/boxWide[f])
	b.Scale = float64(w) / float64(boxWide[f])
	if b.Look = boxLook; f == domain.CountField {
		b.Look.Px = LeadPx
	}
	return b.Area.Max.Y
}

// fields places the parts of a sighting. On its side the question of the
// species is beside it and the boxes are side by side.
func (g *Geometry) fields() {
	const height, step, apart = 162, 190, 30
	g.Fields = make([]image.Rectangle, SightingFields)
	y, wide := BodyTop, g.Width > g.Height
	row := func(i int) {
		g.Fields[i] = rect(Margin, y, g.Room(), height)
		y += step
	}
	row(FieldName)
	if wide {
		name := &g.Fields[FieldName]
		half := (name.Min.X + name.Max.X) / 2
		g.Fields[FieldSure] = image.Rect(half+Margin, name.Min.Y, name.Max.X, name.Max.Y)
		name.Max.X = half
	}
	row(FieldDate)
	if !wide {
		row(FieldSure)
	}
	y += gap
	count := boxWide[domain.CountField]
	if foot := g.box(domain.CountField, Margin, y, count); wide {
		x := Margin + count + apart
		g.box(domain.PlaceField, x, y, g.Right()-x)
		y = foot + apart
	} else {
		y = g.box(domain.PlaceField, Margin, foot+apart, g.Room()) + apart
	}
	row(FieldNote)
	g.Fields[FieldSave] = rect(Margin, g.NavRule-gap-height, g.Room(), height)
}

// Year is where a species' year is drawn: its bars in Bars, months' initials
// under them. Rows are those of a plant, whose labels take PlantLabel at the
// left; none for a species that is not one.
type Year struct {
	Bars  image.Rectangle
	Rows  []image.Rectangle
	Label int // the x of the labels
}

const (
	// InitialDrop is from the foot of the bars to the initials' baseline.
	InitialDrop = 40
	PlantLabel  = 230

	plantRow     = 48
	plantRowStep = 58
	plantRowDrop = 54
)

// Plant is y with room for a plant's rows beneath and labels beside it.
func (y Year) Plant(rows int) Year {
	r := y.Bars
	r.Max.Y -= plantRowDrop + (rows-1)*plantRowStep + plantRow - InitialDrop
	y.Label = r.Min.X
	r.Min.X += PlantLabel
	y.Bars = r
	for i := range rows {
		y.Rows = append(y.Rows, rect(r.Min.X, r.Max.Y+plantRowDrop+i*plantRowStep, r.Dx(), plantRow))
	}
	return y
}

// Month is the place of month m in a row r of twelve.
func Month(r image.Rectangle, m domain.Month) image.Rectangle {
	x := func(i int) int { return r.Min.X + i*r.Dx()/domain.Year }
	return image.Rect(x(int(m)), r.Min.Y, x(int(m)+1), r.Max.Y)
}
