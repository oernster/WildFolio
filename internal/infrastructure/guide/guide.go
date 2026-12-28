// Package guide holds the guide built into the app: its words and counts by
// month in one file, its counts by country in another and each species' picture
// in one of its own. The packing command writes them through Write.
package guide

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path"
	"path/filepath"

	"remarkablepro-common/infrastructure/atomic"

	"wildfolio/internal/domain"
)

//go:embed data
var data embed.FS

const (
	folder  = "data"
	words   = "guide.json"
	lands   = "where.txt"
	picture = "%d.jpg"
)

// ErrBroken is a guide that cannot be read: a fault of the build.
var ErrBroken = errors.New("the built-in guide cannot be read")

type file struct {
	Datasets []string
	Peers    map[string]domain.Counts
	Species  []domain.Species
}

// Load reads the guide built in.
func Load() (*domain.Guide, error) {
	raw, err := data.ReadFile(path.Join(folder, words))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBroken, err)
	}
	where, err := data.ReadFile(path.Join(folder, lands))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBroken, err)
	}
	return read(raw, where)
}

func read(raw, where []byte) (*domain.Guide, error) {
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBroken, err)
	}
	for _, s := range f.Species {
		if _, held := f.Peers[s.Peers]; !held {
			return nil, fmt.Errorf("%w: %s has no peers called %q", ErrBroken, s.Name, s.Peers)
		}
	}
	g := domain.NewGuide(f.Species, f.Peers)
	g.Datasets = f.Datasets
	if err := readWhere(string(where), g); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBroken, err)
	}
	return g, nil
}

// Picture is the picture of the species of a key.
func Picture(key int) (image.Image, error) {
	raw, err := data.ReadFile(path.Join(folder, fmt.Sprintf(picture, key)))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBroken, err)
	}
	return jpeg.Decode(bytes.NewReader(raw))
}

// Write writes a guide and its pictures, by key, under into, the folder this
// package builds in. Whatever was there before is taken away first, so no
// picture outlives its species.
func Write(into string, g *domain.Guide, pictures map[int][]byte) error {
	raw, err := json.MarshalIndent(file{Datasets: g.Datasets, Peers: g.Peers, Species: g.Species}, "", " ")
	if err != nil {
		return err
	}
	old, err := filepath.Glob(filepath.Join(into, folder, "*.jpg"))
	if err != nil {
		return err
	}
	for _, p := range old {
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	for key, body := range pictures {
		if err := atomic.Write(filepath.Join(into, folder, fmt.Sprintf(picture, key)), body); err != nil {
			return err
		}
	}
	if err := atomic.Write(filepath.Join(into, folder, lands), []byte(writtenWhere(g))); err != nil {
		return err
	}
	return atomic.Write(filepath.Join(into, folder, words), append(raw, '\n'))
}
