package application

import (
	"slices"
	"strings"
	"testing"

	"wildfolio/internal/domain"
	"wildfolio/testkit"
)

// option is the choice labelled label among a group's questions.
func option(t *testing.T, g domain.Group, chosen []domain.Choice, heading, label string) Option {
	t.Helper()
	for _, q := range Questions(g, chosen) {
		for _, o := range q.Options {
			if q.Heading == heading && o.Label == label {
				return o
			}
		}
	}
	t.Fatalf("%s is not asked %q with %q", g, heading, label)
	return Option{}
}

const sizeHeading = "Size: nearest to a"

// FR-023: "Any" is chosen until something is; one size takes the place of
// another; colours add up; a second tap takes a choice back.
func TestAnsweringTheQuestions(t *testing.T) {
	t.Parallel()
	const g = domain.Birds
	var chosen []domain.Choice
	tap := func(heading, label string) { chosen = Choose(g, chosen, option(t, g, chosen, heading, label)) }
	if !option(t, g, nil, sizeHeading, "Any").On {
		t.Error("Any is not chosen to start with")
	}
	tap(sizeHeading, "Robin")
	tap(sizeHeading, "Crow")
	tap("Colours", "Red")
	tap("Colours", "Brown")
	if !slices.Equal(chosen, []domain.Choice{{Question: "size", Answer: "crow"}, {Question: "colours", Answer: "red"}, {Question: "colours", Answer: "brown"}}) {
		t.Errorf("chosen: %v", chosen)
	}
	if option(t, g, chosen, sizeHeading, "Any").On || !option(t, g, chosen, sizeHeading, "Crow").On {
		t.Error("the size chosen does not show")
	}
	tap("Colours", "Red")
	tap(sizeHeading, "Any")
	if !slices.Equal(chosen, []domain.Choice{{Question: "colours", Answer: "brown"}}) {
		t.Errorf("left: %v", chosen)
	}
	if option(t, g, nil, "Seen in", "Gardens, towns").Answer.Answer != string(domain.Gardens) {
		t.Error("gardens answer for something else")
	}
}

// FR-025, FR-026: the reasons are the choices agreed with and what is not
// recorded; none has been made yet, the season's.
func TestWhyASpeciesMatches(t *testing.T) {
	t.Parallel()
	d := newKit()
	reasons := func(choices ...domain.Choice) map[string]string {
		out := map[string]string{}
		for _, m := range d.Matches(domain.Birds, choices) {
			out[m.Name] = m.Reason
		}
		return out
	}
	got := reasons(domain.Choice{Question: "size", Answer: "blackbird"}, domain.Choice{Question: "colours", Answer: "red"})
	if got["Waxwing"] != "Agrees on size and red" || got["Redwing"] != "Agrees on red. Size not recorded" {
		t.Errorf("reasons are %v", got)
	}
	if got := reasons(domain.Choice{Question: domain.HabitatKey, Answer: string(domain.Moor)}); got["Waxwing"] != "Habitat not recorded" || len(got) != 1 {
		t.Errorf("on the moor: %v", got)
	}
	if got := reasons(); got["Waxwing"] != "Most recorded Nov to Feb" {
		t.Errorf("with nothing chosen: %v", got)
	}
	for _, words := range []string{MatchesTitle, NoMatch, NotEvery, ClearLast, GuessCredit, MarkHint} {
		if strings.Contains(strings.ToLower(words), "identified") {
			t.Errorf("%q says that something is certain", words)
		}
	}
}

// FR-028.
func TestComparing(t *testing.T) {
	t.Parallel()
	got := newKit().Compare([]int{testkit.Robin, testkit.Waxwing})
	want := [][]Feature{
		{{"Size", "Robin"}, {"Colour", "Brown and red"}, {"Habitat", "Woodland and gardens"}},
		{{"Size", "Blackbird"}, {"Colour", "Grey and red"}, {"Habitat", "Not recorded"}},
	}
	if len(got) != len(want) {
		t.Fatalf("%d are compared", len(got))
	}
	for i, c := range got {
		if !slices.Equal(c.Features, want[i]) {
			t.Errorf("%s: %v, want %v", c.Name, c.Features, want[i])
		}
	}
}
