package sources

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"wildfolio/internal/domain"
)

const creditsHead = `# Sources

What the guide built into WildFolio is made of. ` + "`cmd/packguide`" + ` writes this
file with the guide, so the two always agree.

## Records

The counts of when species are seen come from [GBIF.org](https://www.gbif.org):
records in the United Kingdom from %s, published under CC0 or CC BY 4.0. No
record is held here, only how many there are in each month. These datasets gave
the most:

`

const creditsRest = `
## Flowering and leaf

The months a plant flowers and is in leaf come from Plant Atlas 2020 by the
Botanical Society of Britain and Ireland, under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/):
<https://zenodo.org/records/11092846>.

## Words and pictures

The words are Wikipedia's, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), word for word from
the revision named. The pictures come from Wikimedia Commons, made smaller and
otherwise as they were. Each is linked to its file there and to its licence. A
picture in the public domain has no licence to link: its file says why it is free.

| Species | Article | Picture | Picture by | Picture's licence |
|---|---|---|---|---|
`

// Files are the names of the Wikimedia Commons files the pictures are of, by
// species' key.
type Files map[int]string

// FilesList is where Files are kept, among the lists rather than in the guide,
// so the app never holds them.
const FilesList = "pictures.json"

const (
	commons = "https://commons.wikimedia.org"
	deeds   = "https://creativecommons.org"
)

// attributed is a Creative Commons licence that asks for credit and allows the
// rest, with its version and the country it was written for, if any.
var attributed = regexp.MustCompile(`^CC (BY|BY-SA) (\d\.\d)(?: ([a-z]{2}))?$`)

// licenceAddress is where a licence is published, empty for the public domain.
// It reports false for a licence a picture may not be passed on under.
func licenceAddress(licence string) (string, bool) {
	switch licence {
	case "Public domain":
		return "", true
	case "CC0":
		return deeds + "/publicdomain/zero/1.0/", true
	}
	m := attributed.FindStringSubmatch(licence)
	if m == nil {
		return "", false
	}
	at := deeds + "/licenses/" + strings.ToLower(m[1]) + "/" + m[2] + "/"
	if m[3] != "" {
		at += m[3] + "/"
	}
	return at, true
}

// fileAddress is a file's own page on Wikimedia Commons.
func fileAddress(name string) string {
	return commons + (&url.URL{Path: "/wiki/File:" + strings.ReplaceAll(name, " ", "_")}).String()
}

// Credits are what the guide is made of and who by, as SOURCES.md says it.
func Credits(g *domain.Guide, files Files) string {
	var out strings.Builder
	fmt.Fprintf(&out, creditsHead, strings.Replace(years, ",", " to ", 1))
	cell := strings.NewReplacer("|", `\|`, "\n", " ", "\u2013", "-", "\u2014", "-", "[", `\[`, "]", `\]`)
	for _, d := range g.Datasets {
		fmt.Fprintf(&out, "- %s\n", cell.Replace(d))
	}
	out.WriteString(creditsRest)
	for _, s := range g.Species {
		link := "https://en.wikipedia.org/w/index.php?" + url.Values{"title": {s.Article}, "oldid": {fmt.Sprint(s.Revision)}}.Encode()
		licence := s.Picture.Licence
		if at, _ := licenceAddress(licence); at != "" {
			licence = fmt.Sprintf("[%s](%s)", licence, at)
		}
		file := files[s.Key]
		fmt.Fprintf(&out, "| %s (*%s*) | [%s](%s) | [%s](%s) | %s | %s |\n", s.Name, s.Scientific, cell.Replace(s.Article), link,
			cell.Replace(file), fileAddress(file), cell.Replace(s.Picture.Maker), licence)
	}
	return out.String()
}
