// Package application is what the guide does: the month's page, the species
// and their years, the lists, naming what was seen and the journal, each worded
// for a page. It reaches the disk and the clock only through the ports below.
package application

import (
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"

	"wildfolio/internal/domain"
)

// Logger is where failures go.
type Logger = logging.Logger

// State is what the guide remembers beside the journal. Tools is nil until the
// first are chosen; Bookmarks are the keys of the species kept, the last kept
// first.
type State struct {
	Region    domain.Region
	Tools     *notebook.Tools `json:",omitempty"`
	Bookmarks []int           `json:",omitempty"`
}

// Store keeps one thing between runs. Read answers the zero one when nothing
// is kept.
type Store[T any] interface {
	Read() (T, error)
	Write(T) error
}

// Ports are what the desk reaches the tablet through. Now is the tablet's
// clock; Pick answers a random number from 0 up to below the one it is given.
// Outlines are the countries of the maps.
type Ports struct {
	State     Store[State]
	Journal   Store[[]domain.Sighting]
	Notebooks Notebooks
	Copier    journal.Copier
	Now       func() time.Time
	Pick      func(below int) (int, error)
	Outlines  *countries.Outlines
	Log       Logger
}

// Desk is the guide in use. Only the run loop uses it.
type Desk struct {
	Guide  *domain.Guide
	ports  Ports
	region domain.Region
	marks  []int        // the keys of the species kept, the last kept first
	drawn  domain.Drawn // the species opened by chance

	journal *journal.Journal[domain.Sighting]
	kit     *notebook.Kit // what its notebooks share (FR-052, FR-058)
}

// Open is the guide with the region, the bookmarks and the journal as they were left. What
// cannot be read is logged; the journal says so on its page too.
func Open(g *domain.Guide, ports Ports) *Desk {
	d := &Desk{Guide: g, ports: ports}
	st, err := ports.State.Read()
	if err != nil {
		ports.Log.Printf("what is remembered: %v", err)
	}
	d.bookmarks(st.Bookmarks)
	if st.Region.Held() {
		d.region = st.Region
	}
	d.kit = notebook.NewKit(st.Tools, func(notebook.Tools) { _ = d.remember("the pens") }, ports.Log)
	d.journal = journal.Open(ports.Journal, ports.Notebooks, ports.Log)
	return d
}

// Today is the tablet's day.
func (d *Desk) Today() dates.Date { return dates.Of(d.ports.Now()) }

// ThisMonth is the month of the tablet's day (FR-001).
func (d *Desk) ThisMonth() domain.Month { return domain.Month(d.Today().Month - 1) }

// Region is the one chosen.
func (d *Desk) Region() domain.Region { return d.region }

// SetRegion shows and remembers a region (FR-010).
func (d *Desk) SetRegion(r domain.Region) {
	d.region = r
	_ = d.remember("the region")
}

// remember keeps the region, the tools and the bookmarks; what names the one
// that changed. A failure is logged.
func (d *Desk) remember(what string) error {
	tools := d.kit.Tools()
	err := d.ports.State.Write(State{Region: d.region, Tools: &tools, Bookmarks: d.marks})
	if err != nil {
		d.ports.Log.Printf("keeping %s: %v", what, err)
	}
	return err
}

// Item is a species as the front page and the lists have it.
type Item struct {
	At int // its place in the guide
	domain.Species
	Why  Said
	Year domain.Season
}

func (d *Desk) item(i int, m domain.Month) Item {
	s, year := d.Guide.Species[i], d.Guide.Season(i, d.region)
	return Item{At: i, Species: s, Why: why(s, year, m), Year: year}
}

// Front is the front page of a month (FR-002, FR-005).
type Front struct {
	Month, Region string
	Items         []Item
}

// Front is the page of month m. Another month than this one is led by its
// first highlight.
func (d *Desk) Front(m domain.Month) Front {
	day := 1
	if m == d.ThisMonth() {
		day = d.Today().Day
	}
	f := Front{Month: MonthName(m), Region: regionNames[d.region]}
	for _, i := range d.Guide.Front(m, d.region, day) {
		f.Items = append(f.Items, d.item(i, m))
	}
	return f
}

// MonthNames is a month with the names of its first highlights (FR-009).
type MonthNames struct {
	Name  string
	Three []string
}

// Year is the twelve months.
func (d *Desk) Year() [domain.Year]MonthNames {
	const shown = 3
	var out [domain.Year]MonthNames
	for m := range domain.Month(domain.Year) {
		out[m].Name = MonthName(m)
		in := d.Guide.Highlights(m, d.region)
		for _, i := range in[:min(shown, len(in))] {
			out[m].Three = append(out[m].Three, d.Guide.Species[i].Name)
		}
	}
	return out
}

// Page is a species' page (FR-012 to FR-016, FR-022, FR-035). Kept says that it
// has a bookmark; Recorded that there is a page of where.
type Page struct {
	Item
	Places   string // its habitats
	Credit   string // of its picture: the maker and the licence
	Words    string // the credit of its words
	Borrowed Said
	Beside   string // what its year is measured against
	LastSeen string
	Warning  string

	Kept, Recorded bool
}

// Page is the page of species i.
func (d *Desk) Page(i int) Page {
	it := d.item(i, d.ThisMonth())
	p := Page{
		Item: it, Places: places(it.Habitats), Borrowed: borrowed(it.Year, d.region),
		Credit: fmt.Sprintf(pictureBy, it.Picture.Maker, it.Picture.Licence), Words: fmt.Sprintf(WordsCredit, it.Article),
		Kept: slices.Contains(d.marks, it.Key), Recorded: d.Recorded(i),
	}
	if peers, told := beside[it.Group]; told {
		p.Beside = fmt.Sprintf(besideForm, peers)
	}
	if last, ever := domain.LastSeen(d.journal.Entries(), it.Key); ever {
		p.LastSeen = fmt.Sprintf(lastSeen, last.Format(LongDate))
	}
	if it.Group.Picked() {
		p.Warning = NotFood
	}
	return p
}

func places(habitats []domain.Habitat) string {
	names := make([]string, len(habitats))
	for i, h := range habitats {
		names[i] = string(h)
	}
	if len(names) == 0 {
		return "Habitat " + NotRecorded
	}
	return Capital(atlas.InARow(names))
}

func (d *Desk) items(of []int) []Item {
	out := make([]Item, len(of))
	for n, i := range of {
		out[n] = d.item(i, d.ThisMonth())
	}
	return out
}

// Group is the list of a group (FR-014).
func (d *Desk) Group(g domain.Group) []Item { return d.items(d.Guide.In(g)) }

// Habitat is the list of a habitat (FR-017).
func (d *Desk) Habitat(h domain.Habitat) []Item {
	return d.items(d.Guide.InHabitat(h, d.ThisMonth(), d.region))
}

// Place is a habitat to choose with the key of a species of it, the first of
// its list that no habitat before it shows; Any is false when it has none.
type Place struct {
	Name string
	Key  int
	Any  bool
}

// Places are the habitats in their order.
func (d *Desk) Places() []Place {
	out := make([]Place, len(domain.Habitats))
	shown := map[int]bool{}
	for n, h := range domain.Habitats {
		out[n].Name = Capital(HabitatName(h))
		in := d.Guide.InHabitat(h, d.ThisMonth(), d.region)
		if len(in) == 0 {
			continue
		}
		pick := in[max(0, slices.IndexFunc(in, func(i int) bool { return !shown[i] }))]
		shown[pick] = true
		out[n].Key, out[n].Any = d.Guide.Species[pick].Key, true
	}
	return out
}

// Find is the species letters find, with what to say when there are none
// (FR-018, FR-019).
func (d *Desk) Find(typed string) (found []Item, none string) {
	found = d.items(d.Guide.Find(typed))
	if len(found) == 0 && typed != "" {
		none = fmt.Sprintf(noneFound, typed)
	}
	return found, none
}
