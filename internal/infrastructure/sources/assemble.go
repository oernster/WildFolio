package sources

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"wildfolio/internal/domain"
)

// atOnce is how many species are made at once: each source is still asked one
// question at a time.
const atOnce = 4

// Guide makes the whole guide from the lists, with each species' picture and
// the name of the file it is of, both by its key.
func (m Maker) Guide(ctx context.Context, from Lists) (*domain.Guide, map[int][]byte, Files, error) {
	m.Countries = from.Countries
	peers, err := m.Peers(ctx, from.Peers)
	if err != nil {
		return nil, nil, nil, err
	}
	made, err := m.all(ctx, from.Entries)
	if err != nil {
		return nil, nil, nil, err
	}
	pictures, files := map[int][]byte{}, Files{}
	species, keys := make([]domain.Species, len(made)), make([]int, len(made))
	for i, s := range made {
		species[i], keys[i], pictures[s.Key], files[s.Key] = s.Species, s.Key, s.JPEG, s.File
	}
	g := domain.NewGuide(species, peers)
	g.Countries = from.Countries.Names()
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
