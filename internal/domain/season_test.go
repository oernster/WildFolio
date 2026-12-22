package domain_test

import (
	"slices"
	"testing"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

const kingdom = domain.UnitedKingdom

func TestMonthsGoRoundTheYear(t *testing.T) {
	t.Parallel()
	if got := domain.Month(testkit.December).Next(1); got != testkit.January {
		t.Errorf("after December comes %d", got)
	}
	if got := domain.Month(testkit.January).Next(-1); got != testkit.December {
		t.Errorf("before January comes %d", got)
	}
}

func TestRunsOfMonths(t *testing.T) {
	t.Parallel()
	winter := domain.Span(testkit.November, testkit.February)
	mixed := winter
	mixed[testkit.June] = true
	for name, c := range map[string]struct {
		months domain.Months
		want   []domain.Run
	}{
		"none":            {domain.Months{}, nil},
		"round the end":   {winter, []domain.Run{{First: testkit.November, Last: testkit.February}}},
		"one apart":       {mixed, []domain.Run{{First: testkit.November, Last: testkit.February}, {First: testkit.June, Last: testkit.June}}},
		"the whole year":  {domain.Span(0, domain.Year-1), []domain.Run{{First: 0, Last: domain.Year - 1}}},
		"a run in spring": {domain.Span(testkit.March, testkit.May), []domain.Run{{First: testkit.March, Last: testkit.May}}},
	} {
		if got := c.months.Runs(); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

// FR-015: a peak month is tall, one with no records low.
func TestTheYearOfASpecies(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	if got, want := g.Season(testkit.Waxwing, kingdom).Peaks(), domain.Span(testkit.November, testkit.February); got != want {
		t.Errorf("waxwing peaks in %v, want %v", got, want)
	}
	waxwing := g.Season(testkit.Waxwing, kingdom)
	if waxwing.Bars[testkit.June] != domain.Low || waxwing.Figures[testkit.December] != 3 {
		t.Errorf("waxwing's year is %+v", waxwing)
	}
	if got := g.Season(testkit.Robin, kingdom).Bars[testkit.June]; got != domain.Middling {
		t.Errorf("a species seen all year has a bar of %d", got)
	}
	if got := g.Season(testkit.Newt, kingdom).Bars; got[testkit.December] != domain.Unknown || got[testkit.April] != domain.Tall {
		t.Errorf("newts have bars %v", got)
	}
}

// FR-011: a month a region has too few records in is the whole kingdom's.
func TestAMonthBorrowedFromTheWholeKingdom(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	wales := g.Season(testkit.Waxwing, domain.Wales)
	if want := domain.Span(testkit.December, testkit.December); wales.Borrowed != want {
		t.Errorf("borrowed %v, want %v", wales.Borrowed, want)
	}
	if wales.Counted[testkit.December] != 100 || wales.Counted[testkit.November] != 30 {
		t.Errorf("counted %v", wales.Counted)
	}
	newt := g.Season(testkit.Newt, domain.Wales)
	if newt.Borrowed[testkit.December] || !newt.Borrowed[testkit.April] {
		t.Errorf("the newt borrowed %v", newt.Borrowed)
	}
}

// FR-004: a peak month is a highlight only with records enough, a flowering
// one always.
func TestHighlights(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	want := []int{testkit.Redwing, testkit.Moth, testkit.Shank, testkit.Waxwing, testkit.Gorse}
	if got := g.Highlights(testkit.December, kingdom); !slices.Equal(got, want) {
		t.Errorf("December's highlights are %v, want %v", got, want)
	}
	if got := g.Highlights(testkit.April, kingdom); !slices.Contains(got, testkit.Primrose) || !slices.Contains(got, testkit.Newt) {
		t.Errorf("April's highlights are %v", got)
	}
}

// FR-005, FR-006: each highlight leads in turn; one of every group comes before
// a second of any; the rest of the page has what else is recorded.
func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	want := []int{testkit.Redwing, testkit.Moth, testkit.Shank, testkit.Gorse, testkit.Waxwing, testkit.Bunting, testkit.Limpet, testkit.Otter}
	if got := g.Front(testkit.December, kingdom, 1); !slices.Equal(got, want) {
		t.Errorf("the 1st shows %v, want %v", got, want)
	}
	n := len(g.Highlights(testkit.December, kingdom))
	led := map[int]bool{}
	for day := 1; day <= n; day++ {
		page := g.Front(testkit.December, kingdom, day)
		led[page[0]] = true
		if len(page) != domain.FrontSize {
			t.Errorf("day %d shows %d species", day, len(page))
		}
	}
	if len(led) != n {
		t.Errorf("%d highlights led in %d days", len(led), n)
	}
}

func TestAMonthWithNoHighlights(t *testing.T) {
	t.Parallel()
	whole := testkit.Guide()
	g := domain.NewGuide(whole.Species[testkit.Robin:testkit.Waxwing], whole.Peers)
	if got := g.Front(testkit.June, kingdom, 1); !slices.Equal(got, []int{0}) {
		t.Errorf("shows %v", got)
	}
}

// FR-017: the month's highlights come first, then the names in order.
func TestTheListOfAHabitat(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	want := []int{testkit.Shank, testkit.Moth, testkit.Primrose, testkit.Robin}
	if got := g.InHabitat(domain.Woodland, testkit.December, kingdom); !slices.Equal(got, want) {
		t.Errorf("woodland has %v, want %v", got, want)
	}
}
