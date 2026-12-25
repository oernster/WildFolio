package sources

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"slices"
	"strings"

	"remarkablepro-common/domain/article"

	"wildfolio/internal/domain"
)

// What stops the guide being made.
var (
	// ErrSentence is a sentence that is not in the article's revision word for
	// word (DATA-002).
	ErrSentence = errors.New("a sentence is not in the article")
	// ErrPicture is a picture that may not be passed on (DATA-003).
	ErrPicture = errors.New("the picture cannot be used")
	// ErrEating is a sentence about eating something people pick (FR-022).
	ErrEating = errors.New("a sentence tells of eating it")
)

// Articles reads an article at a revision.
type Articles interface {
	At(ctx context.Context, t article.Topic, revision int64) (article.Article, error)
}

// Images fetches and decodes a picture.
type Images interface {
	Picture(ctx context.Context, link string) (image.Image, error)
}

// Maker makes the guide from its sources.
type Maker struct {
	GBIF     GBIF
	Articles Articles
	Images   Images
	// Within is a picture scaled whole to the largest size room lets it be.
	Within func(img image.Image, room image.Point) image.Image
	Plants map[string]PlantMonths
}

// Made is a species with its picture (a JPEG) and the name of the Wikimedia
// Commons file the picture is of. The name is no part of the species: it can
// say where the picture was taken, which the app never tells (I-9).
type Made struct {
	domain.Species
	JPEG []byte
	File string
}

// The size a picture is kept within (the largest place it is shown in) and
// how closely it keeps to the original.
const (
	keptWidth, keptHeight = 960, 600
	quality               = 88
)

// Species makes one species of the guide.
func (m Maker) Species(ctx context.Context, e Entry) (Made, error) {
	out, err := m.species(ctx, e)
	if err != nil {
		return Made{}, fmt.Errorf("%s: %w", e.Name, err)
	}
	return out, nil
}

func (m Maker) species(ctx context.Context, e Entry) (Made, error) {
	key, err := m.GBIF.Key(ctx, Taxon{Rank: species, Name: e.asked()})
	if err != nil {
		return Made{}, err
	}
	if key != e.Key {
		return Made{}, fmt.Errorf("%w: %s is %d, not %d", ErrName, e.Scientific, key, e.Key)
	}
	a, err := m.Articles.At(ctx, article.Topic{Title: e.Article, Picture: e.Picture}, e.Revision)
	if err != nil {
		return Made{}, err
	}
	if a.Name != e.Article {
		return Made{}, fmt.Errorf("%w: revision %d is of %q", ErrSentence, e.Revision, a.Name)
	}
	if err := holds(a, e); err != nil {
		return Made{}, err
	}
	pic, body, err := m.picture(ctx, a.Main)
	if err != nil {
		return Made{}, err
	}
	records, err := m.GBIF.Count(ctx, key)
	if err != nil {
		return Made{}, err
	}
	plant := m.Plants[e.Scientific]
	s := domain.Species{
		Key: key, Name: e.Name, Scientific: e.Scientific, Also: e.Also, Group: e.Group, Habitats: e.Habitats,
		Article: e.Article, Revision: e.Revision, Opening: strings.Join(sentences(e.Opening), " "), Looks: sentences(e.Looks), Traits: e.Traits(),
		Picture: pic, Peers: e.Peers, Records: records, Flowering: plant.Flowering, Leaf: plant.Leaf,
	}
	return Made{Species: s, JPEG: body, File: a.Main.Name}, nil
}

// eating are the words no sentence about a plant or a fungus may hold, by
// their beginnings.
var eating = []string{"edib", "eat", "eaten", "culinar", "cook", "cuisin", "delicac", "tast", "flavour", "food", "recipe", "jam", "wine", "tea"}

// TellsOfEating reports whether a sentence uses a word about eating.
func TellsOfEating(sentence string) bool {
	for _, w := range strings.FieldsFunc(strings.ToLower(sentence), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if slices.ContainsFunc(eating, func(start string) bool {
			return w == start || len(start) > len("tea") && strings.HasPrefix(w, start)
		}) {
			return true
		}
	}
	return false
}

// holds checks an entry's sentences against its article.
func holds(a article.Article, e Entry) error {
	for _, s := range e.Sentences() {
		if !slices.ContainsFunc(a.Parts, func(p article.Part) bool { return strings.Contains(p.Text, s) }) {
			return fmt.Errorf("%w: %q", ErrSentence, s)
		}
		if e.Group.Picked() && TellsOfEating(s) {
			return fmt.Errorf("%w: %q", ErrEating, s)
		}
	}
	return nil
}

// picture fetches p and keeps it whole within its largest place. Encoding it
// afresh leaves out whatever the camera wrote.
func (m Maker) picture(ctx context.Context, p article.Picture) (domain.Picture, []byte, error) {
	if _, free := licenceAddress(p.Licence); !free || !p.Usable() || p.Author == "" {
		return domain.Picture{}, nil, fmt.Errorf("%w: %q by %q under %q", ErrPicture, p.Name, p.Author, p.Licence)
	}
	img, err := m.Images.Picture(ctx, p.Link)
	if err != nil {
		return domain.Picture{}, nil, fmt.Errorf("%w: %v", ErrPicture, err)
	}
	kept := m.Within(img, image.Pt(keptWidth, keptHeight))
	size := kept.Bounds().Size()
	var out bytes.Buffer
	if err := jpeg.Encode(&out, kept, &jpeg.Options{Quality: quality}); err != nil {
		return domain.Picture{}, nil, fmt.Errorf("%w: %v", ErrPicture, err)
	}
	return domain.Picture{Width: size.X, Height: size.Y, Maker: p.Author, Licence: p.Licence}, out.Bytes(), nil
}

// Peers counts the records of each class species are measured against.
func (m Maker) Peers(ctx context.Context, peers map[string][]Taxon) (map[string]domain.Counts, error) {
	out := map[string]domain.Counts{}
	for name, branches := range peers {
		var keys []int
		for _, t := range branches {
			key, err := m.GBIF.Key(ctx, t)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			keys = append(keys, key)
		}
		counts, err := m.GBIF.Count(ctx, keys...)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[name] = counts
	}
	return out, nil
}
