package application

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

var errFull = errors.New("no room")

// kit is a desk over the made-up guide on 22 December with what it reaches.
type kit struct {
	*Desk
	state   *testkit.Kept[State]
	journal *testkit.Kept[[]domain.Sighting]
	books   *testkit.Notebooks
	table   *testkit.Table
	log     *commonkit.Log
	pick    func(int) (int, error)
}

func (k *kit) open() {
	k.Desk = Open(testkit.Guide(), Ports{
		State: k.state, Pick: k.pick, Outlines: testkit.Outlines(), Journal: k.journal, Notebooks: k.books, Copier: k.table, Log: k.log,
		Now: func() time.Time { return time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC) },
	})
}

func newKit() *kit {
	k := &kit{state: &testkit.Kept[State]{}, journal: &testkit.Kept[[]domain.Sighting]{}, books: &testkit.Notebooks{}, table: &testkit.Table{}, log: &commonkit.Log{}, pick: func(int) (int, error) { return 0, nil }}
	k.open()
	return k
}

func names(items []Item) (out []string) {
	for _, it := range items {
		out = append(out, it.Name)
	}
	return out
}

// FR-001, FR-005, FR-007.
func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	d := newKit()
	f := d.Front(d.ThisMonth())
	if f.Month != "December" || f.Region != "United Kingdom" || len(f.Items) != domain.FrontSize {
		t.Fatalf("the page is %s in %s with %d species", f.Month, f.Region, len(f.Items))
	}
	// Five highlights: the 22nd is led by the second of them.
	if f.Items[0].Name != "Winter moth" {
		t.Errorf("led by %s", f.Items[0].Name)
	}
	if other := d.Front(testkit.January); other.Items[0].Name != "Redwing" {
		t.Errorf("January is led by %s", other.Items[0].Name)
	}
	for _, it := range f.Items {
		if it.Name == "Waxwing" && (it.Why.Full != "Most recorded November to February" || it.Why.Short != "Most recorded Nov to Feb") {
			t.Errorf("waxwing says %+v", it.Why)
		}
	}
}

// FR-007: only the Plant Atlas says that something is in flower.
func TestWhyASpeciesIsShown(t *testing.T) {
	t.Parallel()
	d := newKit()
	for i, want := range map[int]string{
		testkit.Primrose: "In flower March to May", testkit.Gorse: "In flower all year", testkit.Robin: "Recorded all year",
		testkit.Newt: "Most recorded in April",
	} {
		if got := d.item(i, testkit.April).Why.Full; got != want {
			t.Errorf("%d says %q, want %q", i, got, want)
		}
	}
	apart := domain.Span(testkit.February, testkit.April)
	apart[testkit.December] = true
	spells := func(months ...domain.Month) Said {
		var year domain.Season
		for _, m := range months {
			year.Bars[m] = domain.Tall
		}
		return why(domain.Species{}, year, testkit.May)
	}
	if got, want := spells(testkit.May, testkit.August, testkit.September), (Said{"Most recorded in May and August to September", "Most recorded May and Aug to Sep", "May and Aug to Sep"}); got != want {
		t.Errorf("two spells are %+v", got)
	}
	if got := spells(testkit.April, testkit.July, testkit.September); got.Short != "Most recorded at times, Apr to Sep" || got.Least != "Most recorded at times" {
		t.Errorf("three spells are %+v", got)
	}
	if got := when(apart); got.Full != "in February to April and December" || got.Short != "in Feb to Apr and Dec" {
		t.Errorf("months apart say %+v", got)
	}
}

// FR-009.
func TestTheYearsNames(t *testing.T) {
	t.Parallel()
	year := newKit().Year()
	december := year[testkit.December]
	if december.Name != "December" || !slices.Equal(december.Three, []string{"Redwing", "Winter moth", "Velvet shank"}) {
		t.Errorf("December is %+v", december)
	}
}

// FR-010: the region is remembered; one that cannot be kept is still shown.
func TestTheRegion(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.SetRegion(domain.Wales)
	k.open()
	if k.Region() != domain.Wales || k.Front(testkit.December).Region != "Wales" {
		t.Errorf("the region is %d", k.Region())
	}
	k.state.WriteErr = errFull
	if k.SetRegion(domain.England); k.Region() != domain.England || !k.log.Says(errFull.Error()) {
		t.Error("a region that could not be kept was not shown and logged")
	}
	k.state.ReadErr, k.state.Value.Region = errFull, domain.Regions
	if k.open(); k.Region() != domain.UnitedKingdom {
		t.Error("a region that does not exist was used")
	}
	if len(RegionNames()) != int(domain.Regions) {
		t.Error("a region has no name")
	}
}

// FR-011, FR-012, FR-022, FR-035.
func TestTheWordsOfASpeciesPage(t *testing.T) {
	t.Parallel()
	k := newKit()
	k.SetRegion(domain.Wales)
	p := k.Page(testkit.Waxwing)
	if want := "Too few records in Wales in December: these are for the whole United Kingdom."; p.Borrowed.Full != want {
		t.Errorf("borrowed says %q", p.Borrowed.Full)
	}
	if p.Places != "Habitat not recorded" || p.Warning != "" || p.LastSeen != "" || p.Credit != "Picture: Someone, CC BY 4.0" || !strings.Contains(p.Words, "Waxwing") {
		t.Errorf("the page is %+v", p)
	}
	if got := k.Page(testkit.Newt).Borrowed.Short; got != "Too few records in Wales from Feb to Nov: these are for the whole United Kingdom." {
		t.Errorf("the newt's page says %q", got)
	}
	if got := k.Page(testkit.Newt).Borrowed.Least; got != "Too few records in Wales in some months: these are for the whole United Kingdom." {
		t.Errorf("the newt's page says at least %q", got)
	}
	if got := k.Page(testkit.Robin).Places; got != "Woodland and gardens" {
		t.Errorf("a robin lives in %q", got)
	}
	k.SetRegion(domain.UnitedKingdom)
	if got := k.Page(testkit.Primrose); got.Warning != NotFood || got.Borrowed != (Said{}) {
		t.Errorf("the primrose's page is %+v", got)
	}
	s := k.NewSighting(testkit.Robin)
	if _, saved := k.Save(s); !saved || k.Page(testkit.Robin).LastSeen != "Last seen 22 December 2026" {
		t.Errorf("last seen says %q", k.Page(testkit.Robin).LastSeen)
	}
}

// FR-014, FR-017 to FR-019.
func TestTheLists(t *testing.T) {
	t.Parallel()
	d := newKit()
	if got := names(d.Group(domain.Mammals)); !slices.Equal(got, []string{"Otter"}) {
		t.Errorf("mammals are %v", got)
	}
	want := []Place{
		{Name: "Woodland", Key: testkit.Key(testkit.Shank), Any: true}, {Name: "Grassland"},
		{Name: "Heath", Key: testkit.Key(testkit.Gorse), Any: true}, {Name: "Fresh water", Key: testkit.Key(testkit.Otter), Any: true},
		{Name: "Coast", Key: testkit.Key(testkit.Limpet), Any: true}, {Name: "Gardens and towns", Key: testkit.Key(testkit.Robin), Any: true},
		{Name: "Farmland", Key: testkit.Key(testkit.Redwing), Any: true}, {Name: "Mountain and moor"},
	}
	if got := d.Places(); !slices.Equal(got, want) {
		t.Errorf("places %+v", got)
	}
	if got := names(d.Habitat(domain.Coast)); !slices.Equal(got, []string{"Gorse", "Common limpet", "Otter", "Snow bunting"}) {
		t.Errorf("the coast has %v", got)
	}
	if found, none := d.Find("wax"); len(found) != 1 || none != "" {
		t.Errorf("wax finds %v and says %q", names(found), none)
	}
	if _, none := d.Find("zzz"); none != "No species has a word starting with zzz." {
		t.Errorf("zzz says %q", none)
	}
	if _, none := d.Find(""); none != "" {
		t.Errorf("no letters say %q", none)
	}
	for _, g := range domain.Groups {
		if GroupName(g) == "" || Asking(g) == "" {
			t.Errorf("%s has no name or title", g)
		}
	}
	if HabitatName(domain.Moor) != "mountain and moor" || Capital("") != "" {
		t.Error("the moor's name or an empty one is wrong")
	}
}
