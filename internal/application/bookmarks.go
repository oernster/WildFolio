package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"wildfolio/internal/domain"
)

// What the bookmarks say.
const (
	BookmarksTitle  = "Bookmarks"
	BookmarksOrder  = "Last kept first"
	BookmarksCredit = "Pictures: see each species. " + BookmarksHere
	BookmarksHere   = "Kept on this tablet alone."
	NoBookmarks     = "No species are kept yet."
	HowToBookmark   = "Tap Bookmark on the page of a species to keep it here."
	NoteNoBookmark  = atlas.NoteNotKept
)

// bookmarks reads the keys kept; one the guide does not hold is left out
// (FR-082).
func (d *Desk) bookmarks(keys []int) {
	for _, key := range keys {
		if _, held := d.Guide.ByKey(key); held {
			d.marks = append(d.marks, key)
		} else {
			d.ports.Log.Printf("the bookmarks: no species has the key %d", key)
		}
	}
}

// Bookmarks are the species kept, the last kept first (FR-081).
func (d *Desk) Bookmarks() []Item {
	of := make([]int, len(d.marks))
	for n, key := range d.marks {
		of[n], _ = d.Guide.ByKey(key)
	}
	return d.items(of)
}

// Bookmark keeps species i; Forget lets it go. Each answers what to say when
// that cannot be saved, the bookmarks staying as they were (FR-079, FR-080).
func (d *Desk) Bookmark(i int) (note string) {
	return d.mark(append([]int{d.Guide.Species[i].Key}, d.marks...))
}

func (d *Desk) Forget(i int) (note string) {
	key := d.Guide.Species[i].Key
	return d.mark(slices.DeleteFunc(slices.Clone(d.marks), func(k int) bool { return k == key }))
}

func (d *Desk) mark(now []int) (note string) {
	before := d.marks
	d.marks = now
	if d.remember("the bookmarks") != nil {
		d.marks = before
		return NoteNoBookmark
	}
	return ""
}

// AnySpecies is a species chosen by chance from the whole guide: none twice
// until every one has come (FR-083). When no number can be had it is the next
// in the guide's order (FR-084).
func (d *Desk) AnySpecies() (i int) {
	i, d.drawn = d.drawn.Next(len(d.Guide.Species), func(below int) (int, bool) {
		n, err := d.ports.Pick(below)
		if err != nil {
			d.ports.Log.Printf("choosing a species: %v", err)
		}
		return n, err == nil
	})
	return i
}

// beside names the species a year is measured against, for the groups whose
// chart says least of when they are there (FR-091).
var beside = map[domain.Group]string{domain.Ferns: "ferns", domain.Mosses: "mosses", domain.Lichens: "lichens"}
