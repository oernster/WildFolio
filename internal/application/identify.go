package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"wildfolio/internal/domain"
)

// What Identify says.
const (
	MatchesTitle = "Possible matches"
	MarkHint     = "Mark two or three"
	anyChoice    = "Any"

	NoMatch     = "No species here agrees with all of that."
	NotEvery    = "This guide does not hold every species."
	ClearLast   = "Clear the last choice"
	agreesOn    = "Agrees on "
	notRecorded = " " + NotRecorded
)

// asking are the titles of Identify, by group.
var asking = map[domain.Group]string{
	domain.Birds: "Which bird did you see?", domain.Mammals: "Which mammal was it?", domain.Herps: "Which frog or snake?",
	domain.Invertebrates: "Which invertebrate?", domain.Flowers: "Which flower was it?", domain.Trees: "Which tree or shrub?",
	domain.Ferns: "Which fern was it?", domain.Mosses: "Which moss was it?", domain.Lichens: "Which lichen was it?",
	domain.Fungi: "Which fungus was it?", domain.Seashore: "What was on the shore?",
}

// Asking is the title of Identify for a group.
func Asking(g domain.Group) string { return asking[g] }

// questionNames are the questions' headings; featureNames what each asks
// about, said when it is not recorded.
var (
	questionNames = map[string]string{
		"size": "Size: nearest to a", domain.ColourKey: "Colours", domain.HabitatKey: "Seen in", "legs": "Legs", "kind": "Kind",
		"flower": "Flower", "leaves": "Leaves", "shape": "Shape", "body": "It has",
		"frond": "Frond", "growth": "It grows as", "form": "Form",
	}
	featureNames = map[string]string{
		domain.ColourKey: "colour", domain.HabitatKey: "habitat", "body": "form",
	}
)

func featureName(question string) string {
	if name, ok := featureNames[question]; ok {
		return name
	}
	return question
}

// Option is a choice under a question; Answer is empty for "Any".
type Option struct {
	Label  string
	Answer domain.Choice
	On     bool
}

// Asked is a question with its choices.
type Asked struct {
	Heading string
	Options []Option
}

// Questions are what a group is asked with what has been answered (FR-023).
func Questions(g domain.Group, chosen []domain.Choice) []Asked {
	var out []Asked
	for _, q := range domain.Questions(g) {
		none := !slices.ContainsFunc(chosen, func(c domain.Choice) bool { return c.Question == q.Key })
		asked := Asked{Heading: questionNames[q.Key], Options: []Option{{Label: anyChoice, Answer: domain.Choice{Question: q.Key}, On: none}}}
		for _, a := range q.Choices {
			c := domain.Choice{Question: q.Key, Answer: a}
			asked.Options = append(asked.Options, Option{Label: Capital(answerName(c)), Answer: c, On: slices.Contains(chosen, c)})
		}
		out = append(out, asked)
	}
	return out
}

// answerName is an answer as a button and a reason have it.
func answerName(c domain.Choice) string {
	if c.Question == domain.HabitatKey && domain.Habitat(c.Answer) == domain.Gardens {
		return "gardens, towns"
	}
	return c.Answer
}

// Choose is chosen once an option has been tapped: "Any" clears its question,
// a choice made before is taken back and one to a question that takes only one
// answer takes the place of the last.
func Choose(g domain.Group, chosen []domain.Choice, o Option) []domain.Choice {
	same := func(c domain.Choice) bool { return c.Question == o.Answer.Question }
	left := slices.Clone(chosen)
	switch {
	case o.Answer.Answer == "":
		return slices.DeleteFunc(left, same)
	case slices.Contains(chosen, o.Answer):
		return slices.DeleteFunc(left, func(c domain.Choice) bool { return c == o.Answer })
	}
	for _, q := range domain.Questions(g) {
		if q.Key == o.Answer.Question && !q.Several {
			left = slices.DeleteFunc(left, same)
		}
	}
	return append(left, o.Answer)
}

// Match is a possible match with why it is one (FR-025, FR-026).
type Match struct {
	Item
	Reason string
}

// Matches are the species of a group that may be the one seen.
func (d *Desk) Matches(g domain.Group, chosen []domain.Choice) []Match {
	var out []Match
	for _, m := range d.Guide.Matches(g, chosen, d.ThisMonth(), d.region) {
		it := d.item(m.Species, d.ThisMonth())
		reason := it.Why.Short
		if len(chosen) > 0 {
			reason = reasonOf(m)
		}
		out = append(out, Match{Item: it, Reason: reason})
	}
	return out
}

func reasonOf(m domain.Match) string {
	var agrees, missing, said []string
	for _, c := range m.Agrees {
		name := answerName(c)
		if c.Question == "size" {
			name = c.Question
		}
		agrees = append(agrees, name)
	}
	for _, q := range m.NotRecorded {
		missing = append(missing, featureName(q))
	}
	if len(agrees) > 0 {
		said = append(said, agreesOn+atlas.InARow(agrees)+".")
	}
	if len(missing) > 0 {
		said = append(said, Capital(atlas.InARow(missing))+notRecorded+".")
	}
	return strings.TrimSuffix(strings.Join(said, " "), ".")
}

// Feature is a line of the comparison: what is asked and what is recorded.
type Feature struct{ Name, Value string }

// Compared is a species beside others (FR-028).
type Compared struct {
	Item
	Features []Feature
}

// Compare is some species of one group side by side.
func (d *Desk) Compare(of []int) []Compared {
	var out []Compared
	for _, it := range d.items(of) {
		c := Compared{Item: it}
		for _, q := range domain.Questions(it.Group) {
			value := NotRecorded
			if answers := it.Answers(q.Key); len(answers) > 0 {
				value = atlas.InARow(answers)
			}
			c.Features = append(c.Features, Feature{Name: Capital(featureName(q.Key)), Value: Capital(value)})
		}
		out = append(out, c)
	}
	return out
}
