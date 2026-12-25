package sources

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"remarkablepro-common/domain/article"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

// gbif is a pretend GBIF, keeping what it was asked for.
type gbif struct {
	match, month string
	mu           sync.Mutex
	asked        []url.Values
}

func newGBIF() *gbif {
	return &gbif{match: `{"usageKey":7,"status":"ACCEPTED","matchType":"EXACT","rank":"SPECIES"}`, month: `{"name":"12","count":30}`}
}

func (g *gbif) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query()
	g.mu.Lock()
	g.asked = append(g.asked, q)
	g.mu.Unlock()
	switch {
	case strings.HasSuffix(r.URL.Path, "/species/match"):
		fmt.Fprint(w, g.match)
	case strings.Contains(r.URL.Path, "/dataset/"):
		fmt.Fprint(w, `{"title":"Counted `+r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]+`"}`)
	case q.Get("facet") == "datasetKey":
		fmt.Fprint(w, `{"facets":[{"counts":[{"name":"one","count":9},{"name":"two","count":1}]}]}`)
	default:
		fmt.Fprint(w, `{"facets":[{"counts":[`+g.month+`]}]}`)
	}
}

func (g *gbif) serve(t *testing.T) GBIF {
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	return NewGBIF(srv.Client(), srv.URL)
}

// DATA-001: only records in the United Kingdom, of the years counted, of a
// species present, that may be passed on.
func TestWhichRecordsAreCounted(t *testing.T) {
	t.Parallel()
	g := newGBIF()
	counts, err := g.serve(t).Count(t.Context(), 7, 8)
	if err != nil || counts[domain.Wales][testkit.December] != 30 || counts[domain.UnitedKingdom][testkit.January] != 0 {
		t.Errorf("counted %v: %v", counts, err)
	}
	if len(g.asked) != int(domain.Regions) {
		t.Fatalf("asked %d times", len(g.asked))
	}
	for i, q := range g.asked {
		if q.Get("country") != "GB" || q.Get("year") != "2005,2025" || q.Get("occurrenceStatus") != "PRESENT" || len(q["license"]) != 2 || len(q["taxonKey"]) != 2 {
			t.Errorf("asked for %v", q)
		}
		if whole := q.Get("gadmGid") == ""; whole != (i == int(domain.UnitedKingdom)) {
			t.Errorf("region %d asked for %q", i, q.Get("gadmGid"))
		}
	}
	g.month = `{"name":"13","count":1}`
	if _, err := g.serve(t).Count(t.Context(), 7); err == nil {
		t.Error("a thirteenth month was counted")
	}
	titles, err := g.serve(t).Datasets(t.Context(), []int{7})
	if err != nil || len(titles) != 2 || titles[0] != "Counted one" {
		t.Errorf("datasets %q: %v", titles, err)
	}
}

type wiki struct {
	article.Article
	img image.Image
	err error
}

func (w wiki) At(context.Context, article.Topic, int64) (article.Article, error) {
	return w.Article, nil
}

// latest is a wiki asked for an article as it stands now.
type latest struct{ wiki *wiki }

func (l latest) Article(_ context.Context, t article.Topic) (article.Article, error) {
	if t.Title != l.wiki.Name {
		return article.Article{}, l.wiki.err
	}
	return l.wiki.Article, nil
}

func (w wiki) Picture(context.Context, string) (image.Image, error) { return w.img, w.err }

// wide is a picture as wide as its room, in its own shape.
func wide(img image.Image, room image.Point) image.Image {
	size := img.Bounds().Size()
	return image.NewRGBA(image.Rect(0, 0, room.X, room.X*size.Y/size.X))
}

// maker makes the list's robin from an article that says what its entry does.
func maker(t *testing.T, g *gbif) (Maker, *wiki) {
	w := &wiki{img: image.NewRGBA(image.Rect(0, 0, 3000, 1000))}
	w.Name = "European robin"
	w.Parts = []article.Part{{Text: "It is small. It lives in gardens and woods."}, {Text: "It is red: and brown."}}
	w.Main = article.Picture{Name: "A.jpg", Link: "https://example.com/a.jpg", Author: "Someone", Licence: "CC BY 4.0"}
	return Maker{GBIF: g.serve(t), Articles: w, Images: w, Within: wide, Plants: map[string]PlantMonths{"Erithacus rubecula": {Leaf: domain.Span(1, 2)}}}, w
}

// GBIF refuses to be asked about too many species at once; what it says of each
// part is added up.
func TestDatasetsOfManySpecies(t *testing.T) {
	t.Parallel()
	g := newGBIF()
	titles, err := g.serve(t).Datasets(t.Context(), make([]int, 2*together+1))
	if err != nil || !slices.Equal(titles, []string{"Counted one", "Counted two"}) {
		t.Errorf("credited %q: %v", titles, err)
	}
	parts := 0
	for _, q := range g.asked {
		if n := len(q["taxonKey"]); n > together {
			t.Errorf("asked about %d species at once", n)
		} else if n > 0 {
			parts++
		}
	}
	if parts != 3 {
		t.Errorf("asked in %d parts", parts)
	}
}

func TestASpeciesIsMade(t *testing.T) {
	t.Parallel()
	m, _ := maker(t, newGBIF())
	got, err := m.Species(t.Context(), entry(t))
	if err != nil {
		t.Fatal(err)
	}
	if got.Opening != "It is small." || got.Records[domain.UnitedKingdom][testkit.December] != 30 || !got.Leaf[1] {
		t.Errorf("made %+v", got.Species)
	}
	pic, err := jpeg.Decode(bytes.NewReader(got.JPEG))
	if err != nil || pic.Bounds().Size() != image.Pt(960, 320) || got.Picture.Width != 960 {
		t.Errorf("a picture three times as wide as tall came out %+v: %v", got.Picture, err)
	}
	if bytes.Contains(got.JPEG, []byte("Exif")) {
		t.Error("the picture keeps what the camera wrote")
	}
}

// DATA-002 to DATA-004, FR-022: what is wrong stops the guide and is named.
func TestWhatStopsASpecies(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change func(*gbif, *wiki, *Entry)
		want   error
	}{
		"another key":        {func(_ *gbif, _ *wiki, e *Entry) { e.Key = 8 }, ErrName},
		"a synonym":          {func(g *gbif, _ *wiki, _ *Entry) { g.match = strings.Replace(g.match, "ACCEPTED", "SYNONYM", 1) }, ErrName},
		"a likely name":      {func(g *gbif, _ *wiki, _ *Entry) { g.match = strings.Replace(g.match, "EXACT", "FUZZY", 1) }, ErrName},
		"another article":    {func(_ *gbif, w *wiki, _ *Entry) { w.Name = "Robin" }, ErrSentence},
		"a changed sentence": {func(_ *gbif, w *wiki, _ *Entry) { w.Parts[1].Text = "It is red and brown." }, ErrSentence},
		"no maker":           {func(_ *gbif, w *wiki, _ *Entry) { w.Main.Author = "" }, ErrPicture},
		"a closed licence":   {func(_ *gbif, w *wiki, _ *Entry) { w.Main.Licence = "CC BY-NC 4.0" }, ErrPicture},
		"no picture":         {func(_ *gbif, w *wiki, _ *Entry) { w.err = errors.New("gone") }, ErrPicture},
		"eating a flower": {func(_ *gbif, w *wiki, e *Entry) {
			const said = "Its leaves are edible."
			e.Group, e.Looks, w.Parts[1].Text = domain.Flowers, []Told{{Sentence: said}}, said
		}, ErrEating},
	} {
		g, e := newGBIF(), entry(t)
		m, w := maker(t, g)
		c.change(g, w, &e)
		if _, err := m.Species(t.Context(), e); !errors.Is(err, c.want) || !strings.HasPrefix(err.Error(), "Robin: ") {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	for _, s := range []string{"It is steady and beating.", "Its tea-coloured cap", "used in jam"} {
		if TellsOfEating(s) != !strings.Contains(s, "steady") {
			t.Errorf("%q is misread", s)
		}
	}
}

// The whole guide has each species' picture and the names of what was counted;
// everything wrong with the list is told at once.
func TestTheGuideIsMade(t *testing.T) {
	t.Parallel()
	m, _ := maker(t, newGBIF())
	robin := entry(t)
	g, pictures, files, err := m.Guide(t.Context(), []Entry{robin}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := g.ByKey(robin.Key); !ok || len(pictures) != 1 || len(pictures[robin.Key]) == 0 || files[robin.Key] != "A.jpg" || len(g.Datasets) != 2 {
		t.Errorf("made %+v with %d pictures", g, len(pictures))
	}
	wrong, other := robin, robin
	wrong.Key, wrong.Name = 8, "Wrong"
	other.Key, other.Name = 9, "Other"
	_, _, _, err = m.Guide(t.Context(), []Entry{wrong, robin, other}, nil)
	if !errors.Is(err, ErrName) || !strings.Contains(err.Error(), "Wrong: ") || !strings.Contains(err.Error(), "Other: ") {
		t.Errorf("two wrong entries say %v", err)
	}
}

// DATA-006: a licence that asks for credit is linked where it is published; one
// that forbids passing a picture on has no address.
func TestWhereALicenceIsPublished(t *testing.T) {
	t.Parallel()
	for licence, want := range map[string]string{
		"CC0":             "https://creativecommons.org/publicdomain/zero/1.0/",
		"CC BY 2.0":       "https://creativecommons.org/licenses/by/2.0/",
		"CC BY-SA 3.0 de": "https://creativecommons.org/licenses/by-sa/3.0/de/",
		"Public domain":   "",
	} {
		if got, free := licenceAddress(licence); !free || got != want {
			t.Errorf("%s is at %q (%v), want %q", licence, got, free, want)
		}
	}
	for _, closed := range []string{"", "CC BY-NC 4.0", "CC BY-ND 4.0", "CC BY", "GFDL", "CC BY-SA 4.0 or later"} {
		if got, free := licenceAddress(closed); free {
			t.Errorf("%q passed, at %q", closed, got)
		}
	}
}

// DATA-006: the credits link a picture's file and its licence, whatever the
// file is called.
func TestAPictureIsCredited(t *testing.T) {
	t.Parallel()
	g := domain.NewGuide([]domain.Species{{Key: 1, Name: "Robin", Picture: domain.Picture{Maker: "Someone", Licence: "CC BY 4.0"}}}, nil)
	got := Credits(g, Files{1: "A [b] (c).jpg"})
	const want = `| [A \[b\] (c).jpg](https://commons.wikimedia.org/wiki/File:A_%5Bb%5D_%28c%29.jpg) | Someone | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |`
	if !strings.Contains(got, want) {
		t.Errorf("%q is not in %q", want, got)
	}
}

func TestAnArticleIsTold(t *testing.T) {
	t.Parallel()
	_, w := maker(t, newGBIF())
	w.Revision = 5
	w.Parts = append([]article.Part{{Heading: true, Text: "Looks"}, {}}, w.Parts...)
	var out strings.Builder
	if err := Tell(t.Context(), &out, latest{w}, w.Name); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"European robin @ 5\n", `by "Someone" under "CC BY 4.0"`, "== Looks\n0 It is small.\n1 It lives in gardens and woods.\n2 It is red: and brown.\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is not in %q", want, out.String())
		}
	}
	if w.err = errors.New("gone"); Tell(t.Context(), &out, latest{w}, "Another") == nil {
		t.Error("an article that cannot be had was told")
	}
}

func TestPeersAreCounted(t *testing.T) {
	t.Parallel()
	g := newGBIF()
	g.match = strings.Replace(g.match, "SPECIES", "CLASS", 1)
	m, _ := maker(t, g)
	peers, err := m.Peers(t.Context(), map[string][]Taxon{"birds": {{"CLASS", "Aves"}}})
	if err != nil || peers["birds"][domain.UnitedKingdom][testkit.December] != 30 {
		t.Errorf("peers %v: %v", peers, err)
	}
	if _, err := m.Peers(t.Context(), map[string][]Taxon{"birds": {{"ORDER", "Aves"}}}); !errors.Is(err, ErrName) {
		t.Errorf("a class asked for as an order: %v", err)
	}
}

// atlas is a Plant Atlas archive with its sum.
func atlas(t *testing.T, months string) ([]byte, string) {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for name, body := range map[string]string{
		namesFile:  "ddbidOrig,canonical\n1,Primula vulgaris\n",
		monthsFile: "phenFlowerStart,phenFlowerEnd,phenLeafStart,phenLeafEnd,ddbid\n" + months + "\n",
	} {
		f, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(f, body); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(out.Bytes())
	return out.Bytes(), hex.EncodeToString(sum[:])
}

func TestThePlantAtlas(t *testing.T) {
	t.Parallel()
	body, sum := atlas(t, "11,2,NA,NA,1")
	plants, err := ReadPlants(body, sum)
	if want := domain.Span(testkit.November, testkit.February); err != nil || plants["Primula vulgaris"].Flowering != want || plants["Primula vulgaris"].Leaf.Any() {
		t.Errorf("read %v: %v", plants, err)
	}
	if _, err := ReadPlants(body, "another"); !errors.Is(err, ErrPlants) {
		t.Errorf("another file: %v", err)
	}
	for _, months := range []string{"0,2,1,2,1", "1,13,1,2,1", "1,2,x,2,1"} {
		body, sum := atlas(t, months)
		if _, err := ReadPlants(body, sum); !errors.Is(err, ErrPlants) {
			t.Errorf("months %q: %v", months, err)
		}
	}
}

// An answer is asked for once; one that failed is asked for again.
func TestAnswersAreKept(t *testing.T) {
	t.Parallel()
	asked, status := 0, http.StatusBadGateway
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(status)
		fmt.Fprint(w, "words\nand more")
	}))
	t.Cleanup(srv.Close)
	client := &http.Client{Transport: Cached{Folder: t.TempDir(), Next: http.DefaultTransport}}
	for i, want := range []int{http.StatusBadGateway, http.StatusOK, http.StatusOK} {
		resp, err := client.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != want || string(body) != "words\nand more" || resp.Header.Get("Content-Type") != "text/plain" {
			t.Errorf("answer %d: %d %q", i, resp.StatusCode, body)
		}
		status = http.StatusOK
	}
	if asked != 2 {
		t.Errorf("asked %d times", asked)
	}
}
