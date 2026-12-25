package paint

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"wildfolio"
	"wildfolio/internal/application"
	"wildfolio/internal/domain"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/theme"
	"wildfolio/testkit"
)

var both = []layout.Geometry{layout.Landscape, layout.Portrait}

var errNoPicture = errors.New("no such picture")

func noPicture(int) (image.Image, error) { return nil, errNoPicture }

// wall is a picture of one colour.
func wall(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := color.RGBAModel.Convert(theme.Black).(color.RGBA)
	for i := range img.Pix {
		img.Pix[i] = [4]uint8{c.R, c.G, c.B, c.A}[i%4]
	}
	return img
}

func painterIn(t *testing.T, g layout.Geometry, album *Album) *Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	about, err := screens.NewAbout(wildfolio.Manifest, wildfolio.Logo)
	if err != nil {
		t.Fatal(err)
	}
	return New(g, fonts, about, album)
}

func desk() *application.Desk {
	return application.Open(testkit.Guide(), application.Ports{
		State: &testkit.Kept[application.State]{}, Journal: &testkit.Kept[[]domain.Sighting]{}, Notebooks: &testkit.Notebooks{}, Copier: &testkit.Table{}, Log: &commonkit.Log{},
		Now: func() time.Time { return time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC) },
	})
}

// FR-012: a wide picture and a tall one are shown whole, in their own shape
// and as large as their place lets them be.
func TestPicturesKeepTheirShape(t *testing.T) {
	t.Parallel()
	const slack = 1
	for _, size := range []image.Point{{960, 400}, {300, 900}, {500, 500}} {
		album := NewAlbum(func(int) (image.Image, error) { return wall(size.X, size.Y), nil }, &commonkit.Log{})
		for _, g := range both {
			for _, room := range []image.Point{g.Species.Picture.Size(), g.Front.Lead.Picture.Size(), g.Front.Cards[0].Picture.Size()} {
				got := album.All([]want{{1, room}})[0].Bounds().Size()
				if got.X > room.X || got.Y > room.Y || (got.X < room.X-slack && got.Y < room.Y-slack) {
					t.Errorf("%v is drawn %v in %v", size, got, room)
				}
				if tall := got.X * size.Y / size.X; tall < got.Y-slack-size.Y/size.X || tall > got.Y+slack+size.Y/size.X {
					t.Errorf("%v is drawn %v, another shape", size, got)
				}
			}
		}
	}
}

// The album reads a picture once for each size, lets the oldest go and says
// when one cannot be read.
func TestTheAlbum(t *testing.T) {
	t.Parallel()
	var reads atomic.Int32
	album := NewAlbum(func(int) (image.Image, error) { reads.Add(1); return wall(4, 4), nil }, &commonkit.Log{})
	room := image.Pt(2, 2)
	for range 2 {
		if got := album.All([]want{{0, room}, {0, room}}); got[0] == nil || got[0] != got[1] {
			t.Errorf("one picture in two places is %v", got)
		}
	}
	if reads.Load() != 1 {
		t.Errorf("read %d times", reads.Load())
	}
	var page []want
	for key := range albumMost + 1 {
		page = append(page, want{key, room})
	}
	if slices.Contains(album.All(page), nil) {
		t.Error("a page of more than is held lacks a picture")
	}
	if album.All(page[:1]); reads.Load() != albumMost+2 || len(album.held) != albumMost {
		t.Errorf("read %d times, holding %d", reads.Load(), len(album.held))
	}
	for name, read := range map[string]func(int) (image.Image, error){
		errNoPicture.Error():    noPicture,
		"a fault: out of paper": func(int) (image.Image, error) { panic("out of paper") },
	} {
		log := &commonkit.Log{}
		if NewAlbum(read, log).All([]want{{7, room}})[0] != nil || !log.Says("picture of 7: "+name) {
			t.Errorf("a picture that cannot be read is not in the log: %s", name)
		}
	}
}

// A page is still drawn when its picture cannot be read.
func TestAPageWithoutItsPicture(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		d := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{})).Species(desk().Page(testkit.Robin), "")
		if at := g.Species.Picture; d.Frame.At(at.Min.X+at.Dx()/2, at.Min.Y+at.Dy()/2) != color.RGBAModel.Convert(theme.Idle) {
			t.Errorf("%s: the picture's place is not grey", g.Layout)
		}
	}
}

// Whatever does not fit is told of, which is what holds the guide's words to
// their places (tests/fit).
func TestWordsThatDoNotFitAreTold(t *testing.T) {
	t.Parallel()
	const over = 60
	long := strings.TrimSpace(strings.Repeat("word ", over))
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		for name, change := range map[string]func(*application.Page){
			"name":    func(pg *application.Page) { pg.Name = long },
			"credit":  func(pg *application.Page) { pg.Credit = strings.Repeat(long, 2) },
			"habitat": func(pg *application.Page) { pg.Places = long },
			"look":    func(pg *application.Page) { pg.Looks = []string{strings.Repeat(long, 5)} },
			"warning": func(pg *application.Page) { pg.Warning = strings.Repeat(long, 2) },
		} {
			pg := desk().Page(testkit.Robin)
			if d := p.Species(pg, ""); len(d.Cut) != 0 {
				t.Fatalf("%s: the page as it is cuts %q", g.Layout, d.Cut)
			}
			change(&pg)
			if d := p.Species(pg, ""); len(d.Cut) == 0 {
				t.Errorf("%s: a long %s is cut without a word", g.Layout, name)
			}
		}
	}
}

// FR-005: however long the leading species is told of, its article's opening
// stays above the rule under it.
func TestTheLeadStaysAboveItsRule(t *testing.T) {
	t.Parallel()
	const many = 60
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		front := desk().Front(domain.Month(time.December - time.January))
		why := strings.TrimSpace(strings.Repeat("December ", g.Front.Lead.WhyLines*2))
		front.Items[0].Why = application.Said{Full: why, Short: why}
		drawn := func(opening string) *image.RGBA {
			front.Items[0].Opening = opening
			frame := image.NewRGBA(p.Front(front).Frame.Bounds())
			draw.Draw(frame, frame.Bounds(), p.Front(front).Frame, image.Point{}, draw.Src)
			return frame
		}
		end := g.Front.Lead.Tap.Max.Y
		long, none := drawn(strings.Repeat("jumpy ", many)), drawn("")
		if bytes.Equal(long.Pix, none.Pix) {
			t.Errorf("%s: no opening is drawn", g.Layout)
		}
		if from := long.PixOffset(0, end); !bytes.Equal(long.Pix[from:], none.Pix[from:]) {
			t.Errorf("%s: the opening runs over the rule at %d", g.Layout, end)
		}
	}
}

// Everything the app may say has room to be read whole (FR-021, FR-033,
// FR-036, FR-037, FR-038).
func TestEveryNoteFits(t *testing.T) {
	t.Parallel()
	const copied = "/home/root/wildfolio-journal.csv"
	d := desk()
	sighting := d.NewSighting(testkit.Moth)
	sighting.Count = domain.MostCount
	sighting.Date.Month, sighting.Date.Year = time.September, sighting.Date.Year-1
	if note, saved := d.Save(sighting); !saved {
		t.Fatal(note)
	}
	for _, g := range both {
		p := painterIn(t, g, NewAlbum(noPicture, &commonkit.Log{}))
		whole := func(what string, d Drawn) {
			t.Helper()
			for _, words := range d.Cut {
				t.Errorf("%s: %s cuts %q", g.Layout, what, words)
			}
		}
		for _, says := range []string{reader.SaysFetching, reader.SaysOffline, reader.SaysNone, reader.SaysRefused, application.NoteSaved} {
			whole("the species' page", p.Species(d.Page(testkit.Robin), says))
		}
		for _, note := range []string{"", application.NoteSaved, application.NoteRemoved, application.NoteNotRead, application.NoteNotCopied, strings.Replace(application.NoteCopied, "%s", copied, 1)} {
			whole("the journal", p.Journal(d.Journal(), 0, note))
		}
		whole("the empty journal", p.Journal(application.Journal{}, 0, ""))
		for _, note := range []string{"", application.NoteFuture, application.NoteNotKept} {
			whole("a sighting", p.Sighting(application.SightingTitle, note, d.Journal().Rows[0].Sighting))
		}
		none, sorry := d.Find(strings.Repeat("w", len("Seven-spot ladybird")))
		whole("a search", p.Find(application.PickTitle, "", none, sorry, 0, layout.NavJournal))
	}
}
