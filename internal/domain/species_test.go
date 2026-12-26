package domain_test

import (
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/ink"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

// FR-014: every species of a group once, by name.
func TestTheListOfAGroup(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	want := []int{testkit.Redwing, testkit.Robin, testkit.Bunting, testkit.Swallow, testkit.Waxwing}
	if got := g.In(domain.Birds); !slices.Equal(got, want) {
		t.Errorf("birds are %v, want %v", got, want)
	}
	total := 0
	for _, group := range domain.Groups {
		total += len(g.In(group))
	}
	if total != len(g.Species) {
		t.Errorf("the groups hold %d of %d species", total, len(g.Species))
	}
}

// FR-018: any name's words are found, each species once.
func TestFindingBySomeLetters(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	for typed, want := range map[string][]int{
		"erith": {testkit.Robin}, "wax": {testkit.Waxwing}, "zzz": nil,
		"red": {testkit.Robin, testkit.Redwing}, "v": {testkit.Shank, testkit.Primrose, testkit.Newt, testkit.Limpet},
	} {
		got := g.Find(typed)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q finds %v, want %v", typed, got, want)
		}
	}
}

func TestASpeciesByItsKey(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	if i, ok := g.ByKey(testkit.Key(testkit.Otter)); !ok || i != testkit.Otter {
		t.Errorf("the otter is %d, %v", i, ok)
	}
	if _, ok := g.ByKey(1); ok {
		t.Error("a species was found that is not in the guide")
	}
}

func TestRegionsAndGroups(t *testing.T) {
	t.Parallel()
	if !domain.NorthernIreland.Held() || domain.Regions.Held() || domain.Region(-1).Held() {
		t.Error("a region outside the list is held")
	}
	if !domain.Fungi.Picked() || domain.Birds.Picked() {
		t.Error("the groups people pick are wrong")
	}
}

func size(answer string) domain.Choice { return domain.Choice{Question: "size", Answer: answer} }

func colour(answer string) domain.Choice {
	return domain.Choice{Question: domain.ColourKey, Answer: answer}
}

func place(h domain.Habitat) domain.Choice {
	return domain.Choice{Question: domain.HabitatKey, Answer: string(h)}
}

func species(matches []domain.Match) (out []int) {
	for _, m := range matches {
		out = append(out, m.Species)
	}
	return out
}

// FR-023: every group has a question of its own, then colours and places.
func TestTheQuestions(t *testing.T) {
	t.Parallel()
	const most = 4
	for _, group := range domain.Groups {
		qs := domain.Questions(group)
		if len(qs) > most || qs[0].Key == "" || len(qs[len(qs)-1].Choices) != len(domain.Habitats) {
			t.Errorf("%s is asked %+v", group, qs)
		}
	}
}

// FR-024, FR-025: a species that disagrees goes; one with nothing recorded
// stays below those that agree.
func TestNarrowingDown(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	match := func(choices ...domain.Choice) []domain.Match {
		return g.Matches(domain.Birds, choices, testkit.December, kingdom)
	}
	if got, want := species(match()), []int{testkit.Redwing, testkit.Waxwing, testkit.Robin, testkit.Bunting, testkit.Swallow}; !slices.Equal(got, want) {
		t.Errorf("with nothing chosen: %v, want %v", got, want)
	}
	got := match(size("blackbird"), colour("red"))
	if want := []int{testkit.Waxwing, testkit.Redwing}; !slices.Equal(species(got), want) {
		t.Fatalf("matches %v, want %v", species(got), want)
	}
	if len(got[0].Agrees) != 2 || !slices.Equal(got[1].NotRecorded, []string{"size"}) {
		t.Errorf("matches are %+v", got)
	}
	if got := match(colour("green")); len(got) != 0 {
		t.Errorf("green matches %v", species(got))
	}
	woods := match(place(domain.Woodland), place(domain.Gardens))
	if len(woods) != 2 || woods[0].Species != testkit.Robin || !slices.Equal(woods[1].NotRecorded, []string{domain.HabitatKey}) {
		t.Errorf("woods and gardens match %+v", woods)
	}
}

// FR-029.
func TestTheSpeciesMostAlike(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	if got, want := g.Alike(testkit.Robin), []int{testkit.Redwing, testkit.Bunting}; !slices.Equal(got, want) {
		t.Errorf("most like a robin are %v, want %v", got, want)
	}
	if got := g.Alike(testkit.Otter); len(got) != 0 {
		t.Errorf("the only mammal is like %v", got)
	}
}

func TestDates(t *testing.T) {
	t.Parallel()
	d := domain.DateOf(time.Date(2026, time.January, 31, 23, 0, 0, 0, time.UTC))
	if got, want := d.AddMonths(1), (domain.Date{Year: 2026, Month: time.February, Day: 28}); got != want {
		t.Errorf("a month on is %v, want %v", got, want)
	}
	if got, want := d.AddDays(1), (domain.Date{Year: 2026, Month: time.February, Day: 1}); got != want || !got.After(d) || d.After(d) {
		t.Errorf("a day on is %v, want %v", got, want)
	}
	if got := d.Format("2 Jan 2006"); got != "31 Jan 2026" {
		t.Errorf("written %q", got)
	}
}

// FR-032, FR-034, FR-035.
func TestSightings(t *testing.T) {
	t.Parallel()
	g := testkit.Guide()
	early, late := domain.Date{Year: 2026, Month: time.May, Day: 1}, domain.Date{Year: 2026, Month: time.May, Day: 14}
	robin := domain.Sighting{Count: 1}.Of(g.Species[testkit.Robin])
	at := func(s domain.Sighting, id int, d domain.Date) domain.Sighting {
		s.ID, s.Date = id, d
		return s
	}
	all := []domain.Sighting{at(robin, 1, early), at(domain.Sighting{}, 2, early), at(robin, 3, late)}
	domain.LatestFirst(all)
	if all[0].ID != 3 || all[1].ID != 2 || all[2].ID != 1 {
		t.Errorf("the order is %v", all)
	}
	if got := domain.SpeciesSeen(all); got != 1 {
		t.Errorf("%d species seen", got)
	}
	if last, ever := domain.LastSeen(all, robin.Key); !ever || last != late {
		t.Errorf("last seen %v, %v", last, ever)
	}
	if _, ever := domain.LastSeen(all, testkit.Key(testkit.Otter)); ever {
		t.Error("an otter was seen")
	}
}

// FR-032, FR-069: a field is typed or written by hand, whichever was last.
func TestAFieldIsTypedOrWritten(t *testing.T) {
	t.Parallel()
	line := []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 10, Y: 20, W: 4}})}
	typed := map[domain.Field]string{domain.CountField: "30", domain.PlaceField: "The gate"}
	for f, words := range typed {
		s := domain.Sighting{Count: 1, Place: "Here"}.Typing(f, words)
		if got := s.Typed(f); got != words {
			t.Errorf("typed %q, holds %q", words, got)
		}
		if same := s.Written(f, nil); same.Typed(f) != words {
			t.Errorf("no ink took away %q", words)
		}
		s = s.Written(f, line)
		if s.Typed(f) != "" || len(s.Ink[f]) != 1 {
			t.Errorf("once written it holds %q and %d strokes", s.Typed(f), len(s.Ink[f]))
		}
		if same := s.Typing(f, ""); len(same.Ink[f]) != 1 {
			t.Error("typing nothing took the ink away")
		}
		if again := s.Typing(f, words); again.Typed(f) != words || again.Ink[f] != nil {
			t.Errorf("once typed again it holds %+v", again)
		}
		if none := s.Cleared(f); none.Typed(f) != "" || none.Ink[f] != nil {
			t.Errorf("once cleared it holds %+v", none)
		}
		if other := domain.PlaceField - f; s.Typed(other) == "" || s.Ink[other] != nil {
			t.Errorf("the other field was changed: %+v", s)
		}
	}
}
