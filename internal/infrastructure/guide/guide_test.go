package guide

import (
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"wildfolio/internal/domain"
	"wildfolio/internal/infrastructure/sources"
	"wildfolio/testkit"
)

// lists is the folder the species are kept in as text.
var lists = filepath.Join("..", "..", "..", "species")

func built(t *testing.T) *domain.Guide {
	t.Helper()
	g, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// The guide built in is the one the lists make: a list changed without the
// guide being packed again fails here.
func TestTheGuideIsThatOfTheLists(t *testing.T) {
	t.Parallel()
	from, err := sources.ReadLists(os.DirFS(lists))
	if err != nil {
		t.Fatal(err)
	}
	g := built(t)
	if len(from.Entries) != len(g.Species) || len(from.Peers) != len(g.Peers) || !maps.Equal(from.Countries.Names(), g.Countries) {
		t.Fatalf("the lists have %d species, %d peers and %d countries, the guide %d, %d and %d or other names",
			len(from.Entries), len(from.Peers), len(from.Countries), len(g.Species), len(g.Peers), len(g.Countries))
	}
	for i, e := range from.Entries {
		s := g.Species[i]
		var said []string
		for _, l := range e.Looks {
			said = append(said, l.Sentence)
		}
		if s.Key != e.Key || s.Name != e.Name || s.Group != e.Group || s.Article != e.Article || s.Revision != e.Revision ||
			!slices.Equal(s.Looks, said) || !slices.Equal(s.Habitats, e.Habitats) || !reflect.DeepEqual(s.Traits, e.Traits()) {
			t.Errorf("%s differs from its list: pack the guide again", e.Name)
		}
	}
}

// SOURCES.md credits what is built in, no more and no less.
func TestTheCreditsAreThoseOfTheGuide(t *testing.T) {
	t.Parallel()
	said, err := os.ReadFile(filepath.Join(lists, "..", "SOURCES.md"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(lists, sources.FilesList))
	if err != nil {
		t.Fatal(err)
	}
	var files sources.Files
	if err := json.Unmarshal(raw, &files); err != nil {
		t.Fatal(err)
	}
	g := built(t)
	if len(files) != len(g.Species) {
		t.Errorf("%d pictures are named for %d species", len(files), len(g.Species))
	}
	for _, s := range g.Species {
		if files[s.Key] == "" {
			t.Errorf("%s's picture names no file", s.Name)
		}
	}
	if strings.ReplaceAll(string(said), "\r", "") != sources.Credits(g, files) {
		t.Error("SOURCES.md differs from the guide: pack it again")
	}
}

// FR-012, FR-022, DATA-003: every species has its picture, credited and whole;
// nothing people pick is told of as food.
func TestEverySpeciesIsWhole(t *testing.T) {
	t.Parallel()
	g := built(t)
	groups, keys := map[domain.Group]int{}, map[int]bool{}
	for _, s := range g.Species {
		groups[s.Group]++
		if keys[s.Key] {
			t.Errorf("%s has another's key", s.Name)
		}
		keys[s.Key] = true
		pic, err := Picture(s.Key)
		if err != nil {
			t.Errorf("%s: %v", s.Name, err)
			continue
		}
		if pic.Bounds().Size() != image.Pt(s.Picture.Width, s.Picture.Height) || s.Picture.Maker == "" || s.Picture.Licence == "" {
			t.Errorf("%s has a picture %v credited %+v", s.Name, pic.Bounds(), s.Picture)
		}
		for _, words := range append([]string{s.Opening}, s.Looks...) {
			if s.Group.Picked() && sources.TellsOfEating(words) {
				t.Errorf("%s: %q tells of eating", s.Name, words)
			}
		}
	}
	if len(groups) != len(domain.Groups) || len(g.Datasets) == 0 {
		t.Errorf("groups %v, datasets %v", groups, g.Datasets)
	}
}

// FR-004's acceptance over the real counts.
func TestTheHighlightsOfDecember(t *testing.T) {
	t.Parallel()
	g := built(t)
	var names []string
	for _, i := range g.Highlights(testkit.December, domain.UnitedKingdom) {
		names = append(names, g.Species[i].Name)
	}
	for name, want := range map[string]bool{"Winter moth": true, "Waxwing": true, "Swallow": false, "Smooth newt": false} {
		if slices.Contains(names, name) != want {
			t.Errorf("%s a highlight: %v, want %v (%v)", name, !want, want, names)
		}
	}
}

// NFR-PLACE-001: the guide has no field for a place but the five regions; the
// file of where has no more than countries, by their letters.
func TestTheGuideKnowsNoPlaces(t *testing.T) {
	t.Parallel()
	raw, err := data.ReadFile(folder + "/" + words)
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Species []map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	known := []string{"Key", "Name", "Scientific", "Also", "Group", "Habitats", "Article", "Revision", "Opening", "Looks",
		"Traits", "Picture", "Peers", "Records", "Flowering", "Spores", "Leaf"}
	for _, s := range f.Species {
		for field := range s {
			if !slices.Contains(known, field) {
				t.Fatalf("the guide holds %q: does it tell where a species is?", field)
			}
		}
		var regions [][]int
		if err := json.Unmarshal(s["Records"], &regions); err != nil || len(regions) != int(domain.Regions) {
			t.Fatalf("records are by %d regions: %v", len(regions), err)
		}
	}
	told, err := data.ReadFile(folder + "/" + lands)
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`^([A-Z]{2} [\p{L}][\p{L} .,'-]+|[0-9]+( [A-Z]{2}[0-9]+\*?)*)$`)
	for l := range strings.Lines(string(told)) {
		if l = strings.TrimSpace(l); !line.MatchString(l) {
			t.Fatalf("%.60q is neither a country's name nor counts by country", l)
		}
	}
}

// FR-074, FR-075, FR-089, DATA-009: counts are the most first, only a plant is
// introduced and only a fern has spores, never flowers.
func TestWhereTheSpeciesAre(t *testing.T) {
	t.Parallel()
	g := built(t)
	of := func(name string) domain.Species {
		return g.Species[slices.IndexFunc(g.Species, func(s domain.Species) bool { return s.Name == name })]
	}
	for _, s := range g.Species {
		if len(s.Where) == 0 {
			t.Errorf("%s is recorded nowhere", s.Name)
		}
		for i, r := range s.Where {
			if i > 0 && r.Records > s.Where[i-1].Records {
				t.Errorf("%s has more records in %s than in the country before it", s.Name, r.Country)
			}
			if r.Introduced && !slices.Contains([]domain.Group{domain.Flowers, domain.Trees, domain.Ferns}, s.Group) {
				t.Errorf("%s is said to be introduced in %s", s.Name, r.Country)
			}
		}
		if fern := s.Group == domain.Ferns; fern && s.Flowering.Any() || !fern && s.Spores.Any() {
			t.Errorf("%s flowers in %v and has spores in %v", s.Name, s.Flowering, s.Spores)
		}
	}
	var brought []string
	for _, r := range of("Snowdrop").Where {
		if r.Introduced {
			brought = append(brought, r.Country)
		}
	}
	slices.Sort(brought)
	if want := strings.Fields("BE CA EE GB IE IM LT LU LV NL NO SE US"); !slices.Equal(brought, want) {
		t.Errorf("the snowdrop is introduced in %v, want %v", brought, want)
	}
}

func TestAGuideThatCannotBeRead(t *testing.T) {
	t.Parallel()
	const robin = `{"Species":[{"Key":7,"Name":"Robin","Peers":"birds"}],"Peers":{"birds":[]}}`
	if _, err := read([]byte(robin), []byte("GB United Kingdom\n7 GB3*\n")); err != nil {
		t.Fatalf("a whole guide: %v", err)
	}
	for name, raw := range map[string][2]string{
		"not JSON": {"{"}, "no peers": {`{"Species":[{"Name":"Robin","Peers":"birds"}]}`}, "a key of no species": {robin, "8 GB3"}, "no key": {robin, "robin GB3"},
		"a country not named": {robin, "7 GB3"}, "no number": {robin, "GB United Kingdom\n7 GB"}, "no count": {robin, "GB United Kingdom\n7 GBx"}, "none": {robin, "GB United Kingdom\n7 GB0"},
	} {
		if _, err := read([]byte(raw[0]), []byte(raw[1])); !errors.Is(err, ErrBroken) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Picture(-1); !errors.Is(err, ErrBroken) {
		t.Errorf("a picture not held: %v", err)
	}
}

// A guide written is read back the same; no picture outlives its species.
func TestAGuideWrittenIsReadBack(t *testing.T) {
	t.Parallel()
	into := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.Set(0, 0, color.White)
	var body strings.Builder
	if err := jpeg.Encode(&body, img, nil); err != nil {
		t.Fatal(err)
	}
	g := testkit.Guide()
	for _, key := range []int{1, 2} {
		if err := Write(into, g, map[int][]byte{key: []byte(body.String())}); err != nil {
			t.Fatal(err)
		}
	}
	left, err := filepath.Glob(filepath.Join(into, folder, "*.jpg"))
	if err != nil || len(left) != 1 || filepath.Base(left[0]) != "2.jpg" {
		t.Errorf("pictures left: %v, %v", left, err)
	}
	raw, err := os.ReadFile(filepath.Join(into, folder, words))
	if err != nil {
		t.Fatal(err)
	}
	told, err := os.ReadFile(filepath.Join(into, folder, lands))
	if err != nil {
		t.Fatal(err)
	}
	got, err := read(raw, told)
	if err != nil || !reflect.DeepEqual(got, g) {
		t.Errorf("read back differently: %v", err)
	}
}
