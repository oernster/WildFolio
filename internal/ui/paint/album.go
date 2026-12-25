package paint

import (
	"fmt"
	"image"
	"slices"
	"sync"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/canvas"
)

// albumMost is how many pictures are held ready: the most two pages in a row
// show. Full ones of 960 by 600 take 2.3 MB each, so all of them stay well
// inside NFR-MEMORY-001.
const albumMost = 24

// Album is the species' pictures at the sizes they are drawn, scaled once.
type Album struct {
	read  func(key int) (image.Image, error)
	log   logging.Logger
	held  map[want]image.Image
	order []want // the oldest first
}

type want struct {
	key  int
	room image.Point
}

// NewAlbum is an album of the pictures read answers by a species' key.
func NewAlbum(read func(key int) (image.Image, error), log logging.Logger) *Album {
	return &Album{read: read, log: log, held: map[want]image.Image{}}
}

// All are the whole pictures of a page, each as large as its room lets it be;
// nil, with a line in the log, for one that cannot be read. Those not held are
// made side by side: one after another, a page of eight took over a second
// on the tablet.
func (a *Album) All(page []want) []image.Image {
	var missing []want
	for _, w := range page {
		if _, ok := a.held[w]; !ok && !slices.Contains(missing, w) {
			missing = append(missing, w)
		}
	}
	made, faults := make([]image.Image, len(missing)), make([]error, len(missing))
	var wait sync.WaitGroup
	for i, w := range missing {
		wait.Go(func() { made[i], faults[i] = a.fit(w) })
	}
	wait.Wait()
	fresh := map[want]image.Image{}
	for i, w := range missing {
		if faults[i] != nil {
			a.log.Printf("picture of %d: %v", w.key, faults[i])
			continue
		}
		fresh[w] = made[i]
	}
	out := make([]image.Image, len(page))
	for i, w := range page {
		if out[i] = a.held[w]; out[i] == nil {
			out[i] = fresh[w]
		}
	}
	for i, w := range missing {
		if faults[i] == nil {
			a.hold(w, made[i])
		}
	}
	return out
}

// fit reads a picture and scales it. A panic is a picture that cannot be read:
// left alone on its own goroutine it would end the app.
func (a *Album) fit(w want) (img image.Image, err error) {
	defer func() {
		if r := recover(); r != nil {
			img, err = nil, fmt.Errorf("a fault: %v", r)
		}
	}()
	whole, err := a.read(w.key)
	if err != nil {
		return nil, err
	}
	return canvas.Fit(whole, canvas.Inside(whole.Bounds().Size(), w.room)), nil
}

func (a *Album) hold(w want, img image.Image) {
	if len(a.order) == albumMost {
		delete(a.held, a.order[0])
		a.order = a.order[1:]
	}
	a.held[w], a.order = img, append(a.order, w)
}
