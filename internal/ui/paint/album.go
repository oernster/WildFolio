package paint

import (
	"image"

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

// At is the whole picture of a species as large as room lets it be; nil, with
// a line in the log, when it cannot be read.
func (a *Album) At(key int, room image.Point) image.Image {
	w := want{key, room}
	if img, ok := a.held[w]; ok {
		return img
	}
	img, err := a.read(key)
	if err != nil {
		a.log.Printf("picture of %d: %v", key, err)
		return nil
	}
	if len(a.order) == albumMost {
		delete(a.held, a.order[0])
		a.order = a.order[1:]
	}
	fit := canvas.Fit(img, canvas.Inside(img.Bounds().Size(), room))
	a.held[w], a.order = fit, append(a.order, w)
	return fit
}
