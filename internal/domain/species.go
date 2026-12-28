// Package domain is what the guide knows and the rules over it: its species,
// when each is recorded, which are worth looking for, which agree with what
// was seen and what a sighting may hold. It reads no clock, file or network.
package domain

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/letters"
)

// Group is one of the groups of species.
type Group string

const (
	Birds         Group = "birds"
	Mammals       Group = "mammals"
	Herps         Group = "herps"
	Invertebrates Group = "invertebrates"
	Flowers       Group = "flowers"
	Trees         Group = "trees"
	Ferns         Group = "ferns"
	Mosses        Group = "mosses"
	Fungi         Group = "fungi"
	Lichens       Group = "lichens"
	Seashore      Group = "seashore"
)

// Groups are all of them in the order they are shown (FR-085). Ferns have horsetails and
// clubmosses with them, mosses liverworts.
var Groups = []Group{Birds, Mammals, Herps, Invertebrates, Flowers, Trees, Ferns, Mosses, Fungi, Lichens, Seashore}

// Picked reports whether people pick g to eat, so the guide warns against it
// (FR-022, FR-088).
func (g Group) Picked() bool {
	return slices.Contains([]Group{Flowers, Trees, Ferns, Mosses, Fungi, Lichens}, g)
}

// Habitat is where a species lives.
type Habitat string

const (
	Woodland   Habitat = "woodland"
	Grassland  Habitat = "grassland"
	Heath      Habitat = "heath"
	FreshWater Habitat = "fresh water"
	Coast      Habitat = "coast"
	Gardens    Habitat = "gardens"
	Farmland   Habitat = "farmland"
	Moor       Habitat = "moor"
)

// Habitats are all of them in the order they are shown (FR-017).
var Habitats = []Habitat{Woodland, Grassland, Heath, FreshWater, Coast, Gardens, Farmland, Moor}

// Picture is a species' picture: its size and who made it under what licence.
type Picture struct {
	Width, Height  int
	Maker, Licence string
}

// Species is one species as the guide holds it. Key is GBIF's number for it;
// Peers names the class it is measured against; Traits are the answers to its
// group's questions, by the question's key, none for a question its article
// does not answer; Looks are the sentences they come from. Flowering, Spores (of
// a fern) and Leaf are the Plant Atlas's months, empty for a species it does not
// cover. Where are the countries with a record of it, the most records first.
type Species struct {
	Key              int
	Name, Scientific string
	Also             []string
	Group            Group
	Habitats         []Habitat
	Article          string
	Revision         int64
	Opening          string
	Looks            []string
	Traits           map[string][]string
	Picture          Picture
	Peers            string
	Records          Counts
	Flowering, Leaf  Months
	Spores           Months       `json:",omitzero"`
	Where            []RecordedIn `json:"-"`
}

// RecordedIn is a country by its two letters with its records of a species.
// Introduced says that Kew's checklist calls the plant so there.
type RecordedIn struct {
	Country    string
	Records    int
	Introduced bool
}

// Region is a part of the United Kingdom records are counted in.
type Region int

const (
	UnitedKingdom Region = iota
	England
	Scotland
	Wales
	NorthernIreland
	Regions
)

// Held reports whether r is one of the regions.
func (r Region) Held() bool { return r >= UnitedKingdom && r < Regions }

// Counts are records by region and month, January first.
type Counts [Regions][Year]int

// Guide is every species and the records of the classes they are measured
// against. Datasets are the titles of those that gave most of the species'
// records, for About to credit. Countries are the countries' names by their two
// letters.
type Guide struct {
	Species   []Species
	Peers     map[string]Counts
	Datasets  []string
	Countries map[string]string

	folded []string // every name of each species, in the order of names
	owner  []int    // the species a name in folded is of
}

// NewGuide readies a guide for use.
func NewGuide(species []Species, peers map[string]Counts) *Guide {
	g := &Guide{Species: species, Peers: peers}
	for i, s := range species {
		for _, name := range append([]string{s.Name, s.Scientific}, s.Also...) {
			g.folded = append(g.folded, letters.Fold(name))
			g.owner = append(g.owner, i)
		}
	}
	return g
}

// Find are the species with a word of a name starting with typed (FR-018).
func (g *Guide) Find(typed string) []int {
	var out []int
	for _, name := range letters.Find(g.folded, typed) {
		if i := g.owner[name]; !slices.Contains(out, i) {
			out = append(out, i)
		}
	}
	return out
}

// ByKey is the species of a key; false when the guide does not hold it.
func (g *Guide) ByKey(key int) (int, bool) {
	i := slices.IndexFunc(g.Species, func(s Species) bool { return s.Key == key })
	return i, i >= 0
}

// In are the species of a group by name (FR-014).
func (g *Guide) In(group Group) []int {
	return g.named(func(s Species) bool { return s.Group == group })
}

// named are the species keep picks out, by name.
func (g *Guide) named(keep func(Species) bool) []int {
	var out []int
	for i, s := range g.Species {
		if keep(s) {
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, g.byName)
	return out
}

func (g *Guide) byName(i, j int) int {
	return cmp.Compare(letters.Fold(g.Species[i].Name), letters.Fold(g.Species[j].Name))
}
