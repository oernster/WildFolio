package sources

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"

	"remarkablepro-common/domain/article"

	"wildfolio/internal/domain"
)

// atOnce is how many species are made at once: each source is still asked one
// question at a time.
const atOnce = 4

// Guide makes the whole guide from the lists, with each species' picture and
// the name of the file it is of, both by its key.
func (m Maker) Guide(ctx context.Context, entries []Entry, taxa map[string][]Taxon) (*domain.Guide, map[int][]byte, Files, error) {
	peers, err := m.Peers(ctx, taxa)
	if err != nil {
		return nil, nil, nil, err
	}
	made, err := m.all(ctx, entries)
	if err != nil {
		return nil, nil, nil, err
	}
	pictures, files := map[int][]byte{}, Files{}
	species, keys := make([]domain.Species, len(made)), make([]int, len(made))
	for i, s := range made {
		species[i], keys[i], pictures[s.Key], files[s.Key] = s.Species, s.Key, s.JPEG, s.File
	}
	g := domain.NewGuide(species, peers)
	if g.Datasets, err = m.GBIF.Datasets(ctx, keys); err != nil {
		return nil, nil, nil, err
	}
	return g, pictures, files, nil
}

// all makes every entry, a few at once. It tells every fault rather than the
// first alone, so a list is put right in one go.
func (m Maker) all(ctx context.Context, entries []Entry) ([]Made, error) {
	made := make([]Made, len(entries))
	faults := make([]error, len(entries))
	turn := make(chan struct{}, atOnce)
	var wait sync.WaitGroup
	for i, e := range entries {
		wait.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			made[i], faults[i] = m.Species(ctx, e)
		})
	}
	wait.Wait()
	if err := errors.Join(faults...); err != nil {
		return nil, fmt.Errorf("the guide was not made:\n%w", err)
	}
	return made, nil
}

// Latest reads an article as it stands now.
type Latest interface {
	Article(ctx context.Context, t article.Topic) (article.Article, error)
}

// sentence is the end of one, as near as a writer of the list needs.
var sentence = regexp.MustCompile(`([.!?]["”)]?) ([A-Z])`)

// Tell writes the sentences of an article with its revision, its picture and
// the picture's credits, for writing a species into the list.
func Tell(ctx context.Context, out io.Writer, from Latest, title string) error {
	a, err := from.Article(ctx, article.Topic{Title: title})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s @ %d\npicture %q %dx%d by %q under %q\n", a.Name, a.Revision, a.Main.Name, a.Main.Width, a.Main.Height, a.Main.Author, a.Main.Licence)
	n := 0
	for _, p := range a.Parts {
		if p.Heading {
			fmt.Fprintf(out, "== %s\n", p.Text)
			continue
		}
		if p.Text == "" {
			continue
		}
		for s := range strings.SplitSeq(sentence.ReplaceAllString(p.Text, "$1\n$2"), "\n") {
			fmt.Fprintf(out, "%d %s\n", n, s)
			n++
		}
	}
	return nil
}
