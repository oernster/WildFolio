package sources

import (
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/wikipedia"

	"wildfolio/internal/domain"
)

// What stops the guide being made.
var (
	// ErrEating is a sentence about eating something people pick (FR-022).
	ErrEating = errors.New("a sentence tells of eating it")
)

// Maker makes the guide from its sources.
type Maker struct {
	GBIF     GBIF
	Articles wikipedia.Revisions
	// Pictures makes the pictures, none larger than PictureRoom (DATA-003).
	Pictures  freepicture.Maker
	Plants    map[string]PlantMonths
	Countries Countries
}

// Made is a species with its picture (a JPEG) and the name of the Wikimedia
// Commons file the picture is of. The name is no part of the species: it can
// say where the picture was taken, which the app never tells (I-9).
type Made struct {
	domain.Species
	JPEG []byte
	File string
}

// PictureRoom is the largest place a picture is shown in; PictureQuality is how
// closely one keeps to the original.
var PictureRoom = image.Pt(960, 600)

// PictureQuality is of 100.
const PictureQuality = 88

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
		return Made{}, fmt.Errorf("%w: revision %d is of %q", wikipedia.ErrSentence, e.Revision, a.Name)
	}
	if err := holds(a, e); err != nil {
		return Made{}, err
	}
	pic, err := m.Pictures.Make(ctx, a.Main)
	if err != nil {
		return Made{}, err
	}
	records, err := m.GBIF.Count(ctx, key)
	if err != nil {
		return Made{}, err
	}
	where, err := m.Where(ctx, key, e.Group)
	if err != nil {
		return Made{}, err
	}
	plant := m.Plants[e.Scientific]
	s := domain.Species{
		Key: key, Name: e.Name, Scientific: e.Scientific, Also: e.Also, Group: e.Group, Habitats: e.Habitats,
		Article: e.Article, Revision: e.Revision, Opening: strings.Join(sentences(e.Opening), " "), Looks: sentences(e.Looks), Traits: e.Traits(),
		Picture: domain.Picture{Width: pic.Size.X, Height: pic.Size.Y, Maker: pic.Maker, Licence: pic.Licence}, Peers: e.Peers, Records: records, Where: where, Flowering: plant.Flowering, Leaf: plant.Leaf,
	}
	if e.Group == domain.Ferns {
		// What the Plant Atlas calls the flowering of a fern is its spores (FR-089).
		s.Flowering, s.Spores = domain.Months{}, plant.Flowering
	}
	return Made{Species: s, JPEG: pic.JPEG, File: pic.File}, nil
}

// eating are the words no sentence about a plant or a fungus may hold, by
// their beginnings: of eating, of drinking and of taking it as a medicine.
var eating = []string{"edib", "eat", "eaten", "culinar", "cook", "cuisin", "delicac", "tast", "flavour", "food", "recipe", "jam", "wine", "tea", "medicin", "remed"}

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
	if err := wikipedia.Holds(a, e.Sentences()); err != nil {
		return err
	}
	for _, s := range e.Sentences() {
		if e.Group.Picked() && TellsOfEating(s) {
			return fmt.Errorf("%w: %q", ErrEating, s)
		}
	}
	return nil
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
