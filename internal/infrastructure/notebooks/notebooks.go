// Package notebooks keeps the handwritten pages of each sighting in a file of
// their own, named by the sighting's ID (FR-064).
package notebooks

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/infrastructure/statefile"

	"wildfolio/internal/domain/ink"
)

const (
	extension = ".json"
	// format versions the files.
	format = 1
	// fine is how many whole numbers a unit of the page is kept in.
	fine = 10
	// each is how many numbers a point takes: its x, y and width.
	each = 3
)

// ErrDamaged refuses a file that holds no notebook there could be.
var ErrDamaged = errors.New("not a notebook")

// Folder keeps notebooks in a folder, made with the first of them.
type Folder struct {
	path string
	log  logging.Logger
}

// In keeps them at path.
func In(path string, log logging.Logger) Folder { return Folder{path, log} }

func (f Folder) at(id int) string { return filepath.Join(f.path, strconv.Itoa(id)+extension) }

func (f Folder) file(id int) statefile.File[book] { return statefile.New[book](f.at(id), format) }

// Read answers the notebook kept, one of no pages when there is none. A file
// that cannot be read is moved aside.
func (f Folder) Read(id int) (ink.Book, error) {
	b, err := f.file(id).Read()
	return ink.Book(b), err
}

// Write keeps b.
func (f Folder) Write(id int, b ink.Book) error { return f.file(id).Write(book(b)) }

// Remove deletes a notebook if there is one.
func (f Folder) Remove(id int) error {
	if err := os.Remove(f.at(id)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Highest is the highest number a file is kept for, one set aside included.
func (f Folder) Highest() (most int) {
	files, err := os.ReadDir(f.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		f.log.Printf("the notebooks: %v", err)
	}
	for _, file := range files {
		name, _, _ := strings.Cut(file.Name(), ".")
		if id, err := strconv.Atoi(name); err == nil {
			most = max(most, id)
		}
	}
	return most
}

// The notebook as its file has it. A stroke's points are whole numbers, each
// but the first told by how far it is from the one before.
type (
	book ink.Book

	wireBook struct {
		At    int
		Pages []wirePage
	}
	wirePage struct {
		Paper  ink.Paper
		On     int
		Layers []wireLayer
	}
	wireLayer struct {
		Hidden  bool `json:",omitempty"`
		Strokes []wireStroke
	}
	wireStroke struct {
		Pen    ink.Pen
		Hue    ink.Hue
		Points []int
	}
)

// MarshalJSON writes a notebook.
func (b book) MarshalJSON() ([]byte, error) {
	w := wireBook{At: b.At}
	for _, p := range b.Pages {
		page := wirePage{Paper: p.Paper, On: p.On}
		for _, l := range p.Layers {
			layer := wireLayer{Hidden: l.Hidden}
			for _, s := range l.Strokes {
				layer.Strokes = append(layer.Strokes, wireStroke{s.Pen, s.Hue, packed(s.Points)})
			}
			page.Layers = append(page.Layers, layer)
		}
		w.Pages = append(w.Pages, page)
	}
	return json.Marshal(w)
}

// UnmarshalJSON reads a notebook, refusing one that could not have been
// written.
func (b *book) UnmarshalJSON(raw []byte) error {
	var w wireBook
	if err := json.Unmarshal(raw, &w); err != nil {
		return err
	}
	if !within(w.At, len(w.Pages)) {
		return ErrDamaged
	}
	*b = book{At: w.At}
	for _, p := range w.Pages {
		if !within(p.Paper, ink.Papers) || !within(p.On, len(p.Layers)) || len(p.Layers) > ink.MostLayers {
			return ErrDamaged
		}
		page := ink.Page{Paper: p.Paper, On: p.On}
		for _, l := range p.Layers {
			layer := ink.Layer{Hidden: l.Hidden}
			for _, s := range l.Strokes {
				if !within(s.Pen, ink.Pens) || !within(s.Hue, ink.Hues) || len(s.Points) == 0 || len(s.Points)%each != 0 {
					return ErrDamaged
				}
				layer.Strokes = append(layer.Strokes, ink.Drawn(s.Pen, s.Hue, unpacked(s.Points)))
			}
			page.Layers = append(page.Layers, layer)
		}
		b.Pages = append(b.Pages, page)
	}
	return nil
}

func within[T ~int](v, of T) bool { return v >= 0 && v < of }

func packed(points []ink.Point) []int {
	out := make([]int, 0, each*len(points))
	var last [each]int
	for _, p := range points {
		for i, v := range [each]float64{p.X, p.Y, p.W} {
			whole := int(math.Round(v * fine))
			out = append(out, whole-last[i])
			last[i] = whole
		}
	}
	return out
}

func unpacked(numbers []int) []ink.Point {
	out := make([]ink.Point, len(numbers)/each)
	var sum [each]int
	for i := range out {
		for n := range sum {
			sum[n] += numbers[i*each+n]
		}
		out[i] = ink.Point{X: float64(sum[0]) / fine, Y: float64(sum[1]) / fine, W: float64(sum[2]) / fine}
	}
	return out
}
