package sources

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"wildfolio/internal/domain"
)

const robin = `# a comment
Robin
  scientific: Erithacus rubecula
  key: 7
  peers: birds
  also: redbreast, European robin
  habitats: gardens, woodland
  article: European robin @ 42
  open: It is small.
  lives: It lives in gardens and woods.
  look [colours=red,brown;size=robin]: It is red: and brown.
`

func entry(t *testing.T) Entry {
	t.Helper()
	list, err := ReadList(domain.Birds, robin)
	if err != nil || len(list) != 1 {
		t.Fatalf("read %d species: %v", len(list), err)
	}
	return list[0]
}

func TestAListIsRead(t *testing.T) {
	t.Parallel()
	e := entry(t)
	if e.Key != 7 || e.Article != "European robin" || e.Revision != 42 || len(e.Also) != 2 || len(e.Habitats) != 2 {
		t.Errorf("read %+v", e)
	}
	if want := []string{"It is small.", "It lives in gardens and woods.", "It is red: and brown."}; !slices.Equal(e.Sentences(), want) {
		t.Errorf("sentences %q", e.Sentences())
	}
	traits := e.Traits()
	// The colours come in the order they are asked about.
	if !slices.Equal(traits["colours"], []string{"brown", "red"}) || !slices.Equal(traits["size"], []string{"robin"}) {
		t.Errorf("traits %v", traits)
	}
}

func TestTheNameAskedFor(t *testing.T) {
	t.Parallel()
	if e := entry(t); e.asked() != "Erithacus rubecula" {
		t.Errorf("asked for %q", e.asked())
	}
	text := strings.Replace(robin, "  key:", "  author: Linnaeus, 1758\n  key:", 1)
	list, err := ReadList(domain.Birds, text)
	if err != nil {
		t.Fatal(err)
	}
	if e := list[0]; e.asked() != "Erithacus rubecula Linnaeus, 1758" || e.Scientific != "Erithacus rubecula" {
		t.Errorf("asked for %q, shown as %q", e.asked(), e.Scientific)
	}
}

func TestAListThatIsWrong(t *testing.T) {
	t.Parallel()
	for name, change := range map[string][2]string{
		"no key":              {"  key: 7\n", ""},
		"a key that is none":  {"key: 7", "key: seven"},
		"no revision":         {" @ 42", ""},
		"an unknown word":     {"peers:", "piers:"},
		"no colon":            {"key: 7", "key 7"},
		"nothing to look for": {"  look [colours=red,brown;size=robin]: It is red: and brown.\n", ""},
		"no such habitat":     {"gardens, woodland", "gardens, moon"},
		"no habitat sentence": {"  lives: It lives in gardens and woods.\n", ""},
		"no such question":    {"size=robin", "wings=two"},
		"no such answer":      {"size=robin", "size=house"},
		"no answer":           {";size=robin", ";size"},
		"no name":             {"Robin\n", ""},
	} {
		text := strings.Replace(robin, change[0], change[1], 1)
		if text == robin {
			t.Fatalf("%s changes nothing", name)
		}
		if _, err := ReadList(domain.Birds, text); !errors.Is(err, ErrList) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestEveryListIsRead(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{"countries.txt": {Data: []byte("GB = United Kingdom; Great Britain\n")}, "peers.txt": {Data: []byte("# a comment\nbirds = class Aves\nherps = class Amphibia, class Squamata\n")}}
	for _, g := range domain.Groups {
		files[string(g)+".txt"] = &fstest.MapFile{}
	}
	files["birds.txt"].Data = []byte(robin)
	got, err := ReadLists(files)
	if err != nil || len(got.Entries) != 1 || len(got.Countries) != 1 || !slices.Equal(got.Peers["herps"], []Taxon{{"CLASS", "Amphibia"}, {"CLASS", "Squamata"}}) {
		t.Errorf("read %+v: %v", got, err)
	}
	for name, body := range map[string]string{"peers.txt": "birds = Aves", "fungi.txt": "  key: 1", "countries.txt": "GB: United Kingdom"} {
		whole := files[name].Data
		files[name].Data = []byte(body)
		if _, err := ReadLists(files); !errors.Is(err, ErrList) {
			t.Errorf("%s with %q: %v", name, body, err)
		}
		files[name].Data = whole
	}
	for _, name := range []string{"countries.txt", "peers.txt", "birds.txt"} {
		delete(files, name)
		if _, err := ReadLists(files); !errors.Is(err, ErrList) {
			t.Errorf("without %s: %v", name, err)
		}
	}
}
