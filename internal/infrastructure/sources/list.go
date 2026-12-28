// Package sources makes the guide from the list of species kept as text in the
// repository and what GBIF, the Plant Atlas and Wikipedia publish. Only the
// packing command uses it; it stops at the first species anything is wrong
// with (REQUIREMENTS.md 3.4).
package sources

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"wildfolio/internal/domain"
)

// ErrList is a list that cannot be read.
var ErrList = errors.New("the list of species")

// Told is a sentence of an article with the answers it gives, by question.
type Told struct {
	Sentence string
	Answers  map[string][]string
}

// Entry is one species as the list has it: what the guide holds about it that
// no source is asked for. Author is who named it, given where GBIF knows two of
// its scientific name; Lives is the sentence its habitats come from;
// Picture names a file to use in place of the article's own.
type Entry struct {
	Name, Scientific string
	Author           string
	Key              int
	Peers            string
	Also             []string
	Group            domain.Group
	Habitats         []domain.Habitat
	Article, Picture string
	Revision         int64
	Lives            []string
	Opening, Looks   []Told
}

// Sentences are all those taken from the article.
func (e Entry) Sentences() []string {
	return slices.Concat(sentences(e.Opening), e.Lives, sentences(e.Looks))
}

func sentences(told []Told) []string {
	out := make([]string, len(told))
	for i, t := range told {
		out[i] = t.Sentence
	}
	return out
}

// asked is the name GBIF is asked to match.
func (e Entry) asked() string { return strings.TrimSpace(e.Scientific + " " + e.Author) }

// answered are the sentences that may answer a question.
func (e Entry) answered() []Told { return slices.Concat(e.Opening, e.Looks) }

const (
	comment  = "#"
	revision = " @ "
)

// ReadList reads the species of a group. A line starting at the margin names
// one; the lines under it, each a word, a colon and what it says, tell of it.
func ReadList(group domain.Group, text string) ([]Entry, error) {
	var out []Entry
	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r ")
		said := strings.TrimSpace(line)
		if said == "" || strings.HasPrefix(said, comment) {
			continue
		}
		if said == line {
			out = append(out, Entry{Name: line, Group: group})
			continue
		}
		word, rest, ok := strings.Cut(said, ": ")
		if !ok || len(out) == 0 {
			return nil, fmt.Errorf("%w: %s line %d: %q", ErrList, group, n+1, said)
		}
		if err := out[len(out)-1].told(word, rest); err != nil {
			return nil, fmt.Errorf("%w: %s line %d: %v", ErrList, group, n+1, err)
		}
	}
	for _, e := range out {
		if err := e.whole(); err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrList, e.Name, err)
		}
	}
	return out, nil
}

func (e *Entry) told(word, rest string) (err error) {
	word, answers, _ := strings.Cut(word, " ")
	switch word {
	case "scientific":
		e.Scientific = rest
	case "author":
		e.Author = rest
	case "key":
		e.Key, err = strconv.Atoi(rest)
	case "peers":
		e.Peers = rest
	case "also":
		e.Also = parts(rest)
	case "habitats":
		for _, h := range parts(rest) {
			e.Habitats = append(e.Habitats, domain.Habitat(h))
		}
	case "article":
		title, number, _ := strings.Cut(rest, revision)
		e.Article = title
		e.Revision, err = strconv.ParseInt(number, 10, 64)
	case "picture":
		e.Picture = rest
	case "open":
		e.Opening, err = tell(e.Opening, answers, rest)
	case "lives":
		e.Lives = append(e.Lives, rest)
	case "look":
		e.Looks, err = tell(e.Looks, answers, rest)
	default:
		return fmt.Errorf("%q says nothing the list knows", word)
	}
	return err
}

// tell adds a sentence with its answers, written [question=answer,answer;...].
func tell(told []Told, answers, sentence string) ([]Told, error) {
	t := Told{Sentence: sentence, Answers: map[string][]string{}}
	if answers != "" {
		for _, a := range strings.Split(strings.Trim(answers, "[]"), ";") {
			question, given, ok := strings.Cut(a, "=")
			if !ok {
				return nil, fmt.Errorf("%q answers no question", answers)
			}
			t.Answers[question] = parts(given)
		}
	}
	return append(told, t), nil
}

func parts(s string) []string {
	out := strings.Split(s, ",")
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	return out
}

// whole reports what an entry lacks or says that no question offers.
func (e Entry) whole() error {
	switch {
	case e.Scientific == "" || e.Key == 0 || e.Peers == "" || e.Article == "" || e.Revision == 0:
		return errors.New("a scientific name, a key, peers and an article at a revision are needed")
	case len(e.Opening) == 0 || len(e.Looks) == 0:
		return errors.New("an opening and what to look for are needed")
	case len(e.Habitats) > 0 && len(e.Lives) == 0:
		return errors.New("its habitats need the sentence they come from")
	}
	for _, h := range e.Habitats {
		if !slices.Contains(domain.Habitats, h) {
			return fmt.Errorf("no habitat is called %q", h)
		}
	}
	questions := domain.Questions(e.Group)
	for _, l := range e.answered() {
		for key, given := range l.Answers {
			i := slices.IndexFunc(questions, func(q domain.Question) bool { return q.Key == key })
			if i < 0 {
				return fmt.Errorf("its group is not asked %q", key)
			}
			for _, a := range given {
				if !slices.Contains(questions[i].Choices, a) {
					return fmt.Errorf("%q is no answer to %q", a, key)
				}
			}
		}
	}
	return nil
}

// Traits are an entry's answers, each once in the order a question offers
// them.
func (e Entry) Traits() map[string][]string {
	out := map[string][]string{}
	for _, q := range domain.Questions(e.Group) {
		for _, choice := range q.Choices {
			if slices.ContainsFunc(e.answered(), func(l Told) bool { return slices.Contains(l.Answers[q.Key], choice) }) {
				out[q.Key] = append(out[q.Key], choice)
			}
		}
	}
	return out
}

// Taxon is a named branch of the tree of life at a rank.
type Taxon struct{ Rank, Name string }

// ReadPeers reads the classes species are measured against: a name, an equals
// sign and the branches that make it up.
func ReadPeers(text string) (map[string][]Taxon, error) {
	out := map[string][]Taxon{}
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, comment) {
			continue
		}
		name, rest, _ := strings.Cut(line, " = ")
		for _, t := range parts(rest) {
			rank, called, ok := strings.Cut(t, " ")
			if !ok {
				return nil, fmt.Errorf("%w: peers: %q", ErrList, line)
			}
			out[name] = append(out[name], Taxon{Rank: strings.ToUpper(rank), Name: called})
		}
	}
	return out, nil
}

// The files of the lists: one a group by its name; one of the peers; one of the
// countries.
const (
	listExt     = ".txt"
	peerList    = "peers"
	countryList = "countries"
)

// Lists are what the guide is made from: every species, group by group, the
// classes they are measured against and the countries they are counted by.
type Lists struct {
	Entries   []Entry
	Peers     map[string][]Taxon
	Countries Countries
}

// ReadLists reads them all.
func ReadLists(files fs.FS) (out Lists, err error) {
	read := func(name string) string {
		text, failed := fs.ReadFile(files, name+listExt)
		if failed != nil && err == nil {
			err = fmt.Errorf("%w: %v", ErrList, failed)
		}
		return string(text)
	}
	for _, g := range domain.Groups {
		some, wrong := ReadList(g, read(string(g)))
		if err = cmp.Or(err, wrong); err != nil {
			return Lists{}, err
		}
		out.Entries = append(out.Entries, some...)
	}
	var one, other error
	out.Peers, one = ReadPeers(read(peerList))
	out.Countries, other = ReadCountries(read(countryList))
	return out, cmp.Or(err, one, other)
}
