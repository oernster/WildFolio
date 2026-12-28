// Package testkit holds what the guide's tests share: a small made-up guide and
// stores that keep nothing on disk. Only test files may import it; the
// structural guard refuses it anywhere else.
package testkit

import (
	commonkit "remarkablepro-common/testkit"

	"wildfolio/internal/domain"
)

// The made-up guide's species, by their place in it.
const (
	Robin = iota
	Waxwing
	Redwing
	Swallow
	Primrose
	Gorse
	Newt
	Moth
	Otter
	Limpet
	Shank
	Bunting
	Bracken
	Starmoss
	Oakmoss
)

// The months the made-up counts are given for.
const (
	January = iota
	February
	March
	April
	May
	June
	July
	August
	September
	October
	November
	December
)

func flat(n int) (out [domain.Year]int) {
	for m := range out {
		out[m] = n
	}
	return out
}

func in(n int, months ...int) (out [domain.Year]int) {
	for _, m := range months {
		out[m] = n
	}
	return out
}

func counts(kingdom, wales [domain.Year]int) domain.Counts {
	return domain.Counts{domain.UnitedKingdom: kingdom, domain.Wales: wales}
}

// Guide is a guide of fifteen species, the last three plants without flowers. The birds have too few records in Wales in
// December; the amphibians have too few anywhere in January and December.
func Guide() *domain.Guide {
	const most, some, few = 10_000, 2_000, 512
	kingdom, wales, newts := flat(most), flat(some), flat(most)
	wales[December] = few
	newts[January], newts[December] = few, few
	peers := map[string]domain.Counts{"birds": counts(kingdom, wales), "amphibians": counts(newts, [domain.Year]int{}), "rest": counts(kingdom, flat(some))}

	type traits = map[string][]string
	winter := []int{November, December, January, February}
	every := domain.Span(January, December)
	species := []domain.Species{
		Robin: {Name: "Robin", Scientific: "Erithacus rubecula", Also: []string{"Redbreast"}, Group: domain.Birds,
			Habitats: []domain.Habitat{domain.Woodland, domain.Gardens}, Traits: traits{"size": {"robin"}, "colours": {"brown", "red"}}, Records: counts(flat(100), flat(10))},
		Waxwing: {Name: "Waxwing", Scientific: "Bombycilla garrulus", Group: domain.Birds,
			Traits: traits{"size": {"blackbird"}, "colours": {"grey", "red"}}, Records: counts(in(100, winter...), in(30, winter...))},
		Redwing: {Name: "Redwing", Scientific: "Turdus iliacus", Group: domain.Birds, Habitats: []domain.Habitat{domain.Farmland},
			Traits: traits{"colours": {"red", "brown"}}, Records: counts(in(50, December, January), in(5, December))},
		Swallow: {Name: "Swallow", Scientific: "Hirundo rustica", Group: domain.Birds, Habitats: []domain.Habitat{domain.Farmland},
			Traits: traits{"size": {"robin"}, "colours": {"blue", "white"}}, Records: counts(in(80, May, June, July, August), [domain.Year]int{})},
		Primrose: {Name: "Primrose", Scientific: "Primula vulgaris", Group: domain.Flowers, Habitats: []domain.Habitat{domain.Woodland},
			Traits: traits{"colours": {"yellow"}}, Records: counts(in(90, March, April, May), [domain.Year]int{}),
			Flowering: domain.Span(March, May), Leaf: every},
		Gorse: {Name: "Gorse", Scientific: "Ulex europaeus", Group: domain.Trees, Habitats: []domain.Habitat{domain.Heath, domain.Coast},
			Traits: traits{"leaves": {"spiny"}, "colours": {"yellow"}}, Records: counts(flat(40), [domain.Year]int{}), Flowering: every, Leaf: every},
		Newt: {Name: "Smooth newt", Scientific: "Lissotriton vulgaris", Group: domain.Herps, Habitats: []domain.Habitat{domain.FreshWater},
			Traits: traits{"legs": {"with legs"}}, Records: counts(in(93, December, April), [domain.Year]int{}), Peers: "amphibians"},
		Moth: {Name: "Winter moth", Scientific: "Operophtera brumata", Group: domain.Invertebrates, Habitats: []domain.Habitat{domain.Woodland},
			Traits: traits{"kind": {"butterfly or moth"}, "colours": {"brown", "grey"}}, Records: counts(in(60, November, December), [domain.Year]int{})},
		Otter: {Name: "Otter", Scientific: "Lutra lutra", Group: domain.Mammals, Habitats: []domain.Habitat{domain.FreshWater, domain.Coast},
			Traits: traits{"size": {"fox"}, "colours": {"brown"}}, Records: counts(flat(30), [domain.Year]int{})},
		Limpet: {Name: "Common limpet", Scientific: "Patella vulgata", Group: domain.Seashore, Habitats: []domain.Habitat{domain.Coast},
			Traits: traits{"body": {"shell"}, "colours": {"grey"}}, Records: counts(flat(25), [domain.Year]int{})},
		Shank: {Name: "Velvet shank", Scientific: "Flammulina velutipes", Group: domain.Fungi, Habitats: []domain.Habitat{domain.Woodland},
			Traits: traits{"shape": {"cap on a stem"}, "colours": {"orange"}}, Records: counts(in(40, December, January, February), [domain.Year]int{})},
		Bunting: {Name: "Snow bunting", Scientific: "Plectrophenax nivalis", Group: domain.Birds, Habitats: []domain.Habitat{domain.Coast},
			Traits: traits{"size": {"robin"}, "colours": {"white"}}, Records: counts(in(5, December), [domain.Year]int{})},
		Bracken: {Name: "Bracken", Scientific: "Pteridium aquilinum", Group: domain.Ferns, Habitats: []domain.Habitat{domain.Heath},
			Traits: traits{"frond": {"feathery"}, "colours": {"green"}}, Records: counts(flat(20), [domain.Year]int{}),
			Spores: domain.Span(July, August), Leaf: domain.Span(May, October)},
		Starmoss: {Name: "Star moss", Scientific: "Syntrichia ruralis", Group: domain.Mosses, Habitats: []domain.Habitat{domain.Heath},
			Traits: traits{"growth": {"cushion or tuft"}, "colours": {"green"}}, Records: counts(flat(20), [domain.Year]int{})},
		Oakmoss: {Name: "Oakmoss", Scientific: "Evernia prunastri", Group: domain.Lichens, Habitats: []domain.Habitat{domain.Heath},
			Traits: traits{"form": {"shrubby"}, "colours": {"grey"}}, Records: counts(flat(20), [domain.Year]int{})},
	}
	for i := range species {
		s := &species[i]
		s.Key = Key(i)
		if s.Peers == "" {
			s.Peers = "rest"
			if s.Group == domain.Birds {
				s.Peers = "birds"
			}
		}
		s.Article, s.Revision = s.Name, int64(i)+1
		s.Opening = "The " + s.Name + " is a made-up entry."
		s.Looks = []string{"It looks like itself."}
		s.Picture = domain.Picture{Width: 300, Height: 200, Maker: "Someone", Licence: "CC BY 4.0"}
	}
	g := domain.NewGuide(species, peers)
	g.Datasets = []string{"Some records"}
	recorded(g)
	return g
}

// Key is the number of the species at a place in the made-up guide.
func Key(i int) int {
	const first = 100
	return first + i
}

// Kept is a store holding its value in memory.
type Kept[T any] struct {
	Value             T
	ReadErr, WriteErr error
}

// Read answers the value kept.
func (k *Kept[T]) Read() (T, error) { return k.Value, k.ReadErr }

// Write keeps v unless it is told to fail.
func (k *Kept[T]) Write(v T) error {
	if k.WriteErr == nil {
		k.Value = v
	}
	return k.WriteErr
}

// The stand-ins every journal's tests share: notebooks by their numbers and a
// copier that keeps the last copy made, which says it is at CopyPath.
type (
	Notebooks = commonkit.Numbered
	Table     = commonkit.Table
)

const CopyPath = commonkit.CopyPath
