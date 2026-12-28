package fit

import (
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/countries"
	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/testkit"
)

// open is the desk over the guide built in and the maps, with a way to choose.
func open(t *testing.T, pick func(int) (int, error)) *application.Desk {
	t.Helper()
	g, err := guide.Load()
	if err != nil {
		t.Fatal(err)
	}
	outlines, err := countries.Load()
	if err != nil {
		t.Fatal(err)
	}
	return application.Open(g, application.Ports{
		State: &testkit.Kept[application.State]{}, Journal: &testkit.Kept[[]domain.Sighting]{}, Notebooks: &testkit.Notebooks{},
		Now: now, Log: &commonkit.Log{}, Outlines: outlines.Apart(), Pick: pick,
	})
}

func species(t *testing.T, d *application.Desk, name string) int {
	t.Helper()
	i := slices.IndexFunc(d.Guide.Species, func(s domain.Species) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("the guide has no %s", name)
	}
	return i
}

// FR-070, FR-075, FR-076: the acceptance examples over the counts built in.
func TestWhereOverTheGuide(t *testing.T) {
	t.Parallel()
	d := open(t, nil)
	w := d.Where(species(t, d, "Waxwing"))
	if first := w.Countries[0]; w.Total != "Countries: 62" || first.Name != "Sweden" || first.Count != "348,078" {
		t.Errorf("the waxwing: %s, first %+v", w.Total, first)
	}
	for _, name := range []string{"Waxwing", "Fir clubmoss"} {
		w := d.Where(species(t, d, name))
		if w.Introduced != "" || strings.Contains(w.Credit, "Kew") || slices.ContainsFunc(w.Countries, func(c application.Country) bool { return c.Introduced }) {
			t.Errorf("%s says something of introduction: %q, %q", name, w.Introduced, w.Credit)
		}
	}
	if got := d.Where(species(t, d, "Snowdrop")).Introduced; got != "Introduced (Kew): 13" {
		t.Errorf("the snowdrop says %q", got)
	}
}

// FR-073: no page of where says a species lives in a country or does not.
func TestThePagesOfWhereClaimNothing(t *testing.T) {
	t.Parallel()
	d := open(t, nil)
	for i, s := range d.Guide.Species {
		w := d.Where(i)
		said := strings.ToLower(strings.Join([]string{
			application.WhereTitle, application.WhereNote, application.CountHeading, w.Total, w.Introduced, w.Credit, w.One(""), w.One(w.Countries[0].Code),
		}, " "))
		for _, claim := range []string{"lives", "native", "absent", "found in", "range"} {
			if strings.Contains(said, claim) {
				t.Errorf("%s: the page says %q: %s", s.Name, claim, said)
			}
		}
	}
}

// FR-077, FR-078: French Guiana has its own count, not that of France; Gibraltar
// has no outline and stands in the list.
func TestLandsCountedApart(t *testing.T) {
	t.Parallel()
	d := open(t, nil)
	const wide, tall = 1300, 520
	w := d.Where(species(t, d, "Waxwing"))
	m := w.Map
	m.Frame = application.World.On(application.World.Whole(), wide, tall)
	at := func(lon, lat float64) string {
		x, y := m.Pixel(geography.Place{Lon: lon, Lat: lat})
		return w.One(d.CountryAt(m, image.Pt(int(x), int(y))))
	}
	if france, guiana := at(3, 46), at(-53, 4); !strings.HasPrefix(france, "France: ") || france == "France: none" || guiana != "French Guiana: none" {
		t.Errorf("the waxwing: %q and %q", france, guiana)
	}
	const gibraltar = "GI"
	if m.Outlines.Land(gibraltar) != nil {
		t.Fatal("Gibraltar has an outline now: name another land without one")
	}
	robin := d.Where(species(t, d, "Robin"))
	if !slices.ContainsFunc(robin.Countries, func(c application.Country) bool { return c.Name == "Gibraltar" }) {
		t.Error("the robin's list leaves Gibraltar out")
	}
}

// FR-083, FR-084: as many taps as there are species open every one of them.
func TestAnySpeciesOpensThemAll(t *testing.T) {
	t.Parallel()
	turn := 0
	d := open(t, func(below int) (int, error) {
		const step = 7919 // a prime, for an order unlike the guide's
		turn += step
		return turn % below, nil
	})
	opened, last := map[int]bool{}, -1
	for range d.Guide.Species {
		last = d.AnySpecies()
		opened[last] = true
	}
	if len(opened) != len(d.Guide.Species) {
		t.Errorf("%d taps opened %d species", len(d.Guide.Species), len(opened))
	}
	if again := d.AnySpecies(); again == last {
		t.Errorf("%s came twice running", d.Guide.Species[last].Name)
	}
}

// FR-085 to FR-090: the three groups, their first questions and the months of a
// fern, by the acceptance examples.
func TestTheThreeGroups(t *testing.T) {
	t.Parallel()
	d := open(t, nil)
	for group, want := range map[domain.Group]int{domain.Ferns: 30, domain.Mosses: 34, domain.Lichens: 26} {
		if got := d.Group(group); len(got) != want {
			t.Errorf("%d are listed as %s, want %d", len(got), group, want)
		}
		for _, it := range d.Group(group) {
			if p := d.Page(species(t, d, it.Name)); p.Warning != application.NotFood {
				t.Errorf("%s warns %q", it.Name, p.Warning)
			}
		}
	}
	reason := func(g domain.Group, name string, chosen ...domain.Choice) string {
		for _, m := range d.Matches(g, chosen) {
			if m.Name == name {
				return m.Reason
			}
		}
		return "not listed"
	}
	fern := reason(domain.Ferns, "Soft shield fern", domain.Choice{Question: "frond", Answer: "feathery"}, domain.Choice{Question: domain.HabitatKey, Answer: "woodland"})
	if fern != "Agrees on feathery and woodland" {
		t.Errorf("the soft shield fern: %s", fern)
	}
	lichen := reason(domain.Lichens, "Monk's-hood lichen", domain.Choice{Question: "form", Answer: "leafy"}, domain.Choice{Question: domain.ColourKey, Answer: "yellow"})
	if !strings.HasSuffix(lichen, "Form not recorded") {
		t.Errorf("the monk's-hood lichen: %s", lichen)
	}
	polypody, horsetail := d.Page(species(t, d, "Common polypody")), d.Page(species(t, d, "Field horsetail"))
	if polypody.Flowering.Any() || !polypody.Spores.Any() || strings.Contains(polypody.Why.Full, "flower") {
		t.Errorf("the polypody says %q", polypody.Why.Full)
	}
	if horsetail.Spores.Any() || !horsetail.Leaf.Any() {
		t.Errorf("the horsetail has spores in %v and leaves in %v", horsetail.Spores, horsetail.Leaf)
	}
}
