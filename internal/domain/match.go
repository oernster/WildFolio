package domain

import (
	"cmp"
	"slices"
)

// Question is one thing asked about a sighting: Several says more than one of
// its choices may be true at once, such as colours.
type Question struct {
	Key     string
	Choices []string
	Several bool
}

// The keys of the questions every group is asked.
const (
	ColourKey  = "colours"
	HabitatKey = "habitats"
)

// Colours are the ones asked about.
var Colours = []string{"black", "white", "grey", "brown", "red", "orange", "yellow", "green", "blue", "purple", "pink"}

// first is the question of its own each group is asked first.
var first = map[Group]Question{
	Birds:         {Key: "size", Choices: []string{"robin", "blackbird", "crow", "bigger"}},
	Mammals:       {Key: "size", Choices: []string{"mouse", "rabbit", "fox", "bigger"}},
	Herps:         {Key: "legs", Choices: []string{"with legs", "no legs"}},
	Invertebrates: {Key: "kind", Choices: []string{"butterfly or moth", "beetle", "bee or wasp", "spider"}},
	Flowers:       {Key: "flower", Choices: []string{"bell or tube", "open petals"}},
	Trees:         {Key: "leaves", Choices: []string{"spiny", "lobed", "toothed", "plain edged"}},
	Ferns:         {Key: "frond", Choices: []string{"undivided", "once divided", "feathery", "stems only"}},
	Mosses:        {Key: "growth", Choices: []string{"cushion or tuft", "mat", "flat lobes"}},
	Fungi:         {Key: "shape", Choices: []string{"cap on a stem", "cup or ear", "bracket", "ball"}},
	Lichens:       {Key: "form", Choices: []string{"leafy", "shrubby", "crust", "cups"}},
	Seashore:      {Key: "body", Choices: []string{"shell", "legs and claws", "arms", "tentacles"}},
}

// Questions are what a group is asked, in order (FR-023).
func Questions(g Group) []Question {
	where := Question{Key: HabitatKey}
	for _, h := range Habitats {
		where.Choices = append(where.Choices, string(h))
	}
	return []Question{first[g], {Key: ColourKey, Choices: Colours, Several: true}, where}
}

// Answers are what s is known to answer to a question; none when it is not
// recorded.
func (s Species) Answers(question string) []string {
	if question != HabitatKey {
		return s.Traits[question]
	}
	out := make([]string, len(s.Habitats))
	for i, h := range s.Habitats {
		out[i] = string(h)
	}
	return out
}

// Choice is one answer the reader gave.
type Choice struct{ Question, Answer string }

// Match is a species that may be the one seen: the choices it Agrees with and
// the questions it has no answer Recorded for.
type Match struct {
	Species     int
	Agrees      []Choice
	NotRecorded []string
}

// Matches are the species of a group that agree with every choice they have an
// answer for, those agreeing on most first, then the highlights of month m
// (FR-024, FR-025).
func (g *Guide) Matches(group Group, choices []Choice, m Month, r Region) []Match {
	var out []Match
species:
	for _, i := range g.highlightsFirst(g.In(group), m, r) {
		match := Match{Species: i}
		for _, c := range choices {
			known := g.Species[i].Answers(c.Question)
			switch {
			case slices.Contains(known, c.Answer):
				match.Agrees = append(match.Agrees, c)
			case len(known) > 0:
				continue species
			case !slices.Contains(match.NotRecorded, c.Question):
				match.NotRecorded = append(match.NotRecorded, c.Question)
			}
		}
		out = append(out, match)
	}
	slices.SortStableFunc(out, func(a, b Match) int { return cmp.Compare(len(b.Agrees), len(a.Agrees)) })
	return out
}

// MostCompared is how many species can stand side by side (FR-028).
const MostCompared = 3

// Alike are the other species of i's group that share most answers with it, by
// name where they share as many (FR-029).
func (g *Guide) Alike(i int) []int {
	shared := func(j int) int {
		n := 0
		for _, q := range Questions(g.Species[i].Group) {
			for _, a := range g.Species[j].Answers(q.Key) {
				n += b2i(slices.Contains(g.Species[i].Answers(q.Key), a))
			}
		}
		return n
	}
	others := slices.DeleteFunc(g.In(g.Species[i].Group), func(j int) bool { return j == i })
	slices.SortStableFunc(others, func(a, b int) int { return cmp.Compare(shared(b), shared(a)) })
	return others[:min(len(others), MostCompared-1)]
}
