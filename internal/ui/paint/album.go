package paint

import (
	"image"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/album"
)

// albumMost is how many pictures are held ready: the most two pages in a row
// show. Full ones of 960 by 600 take 2.3 MB each, so all of them stay well
// inside NFR-MEMORY-001.
const albumMost = 24

// Album is the species' pictures at the sizes they are drawn, by their keys.
type Album = album.Album[int]

type want = album.Want[int]

// NewAlbum is an album of the pictures read answers.
func NewAlbum(read func(key int) (image.Image, error), log logging.Logger) *Album {
	return album.New(read, albumMost, log)
}
