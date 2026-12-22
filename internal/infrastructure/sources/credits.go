package sources

import (
	"fmt"
	"net/url"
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
otherwise as they were.

| Species | Article | Picture by | Picture's licence |
|---|---|---|---|
`

// Credits are what the guide is made of and who by, as SOURCES.md says it.
func Credits(g *domain.Guide) string {
	var out strings.Builder
	fmt.Fprintf(&out, creditsHead, strings.Replace(years, ",", " to ", 1))
	cell := strings.NewReplacer("|", `\|`, "\n", " ", "\u2013", "-")
	for _, d := range g.Datasets {
		fmt.Fprintf(&out, "- %s\n", cell.Replace(d))
	}
	out.WriteString(creditsRest)
	for _, s := range g.Species {
		link := "https://en.wikipedia.org/w/index.php?" + url.Values{"title": {s.Article}, "oldid": {fmt.Sprint(s.Revision)}}.Encode()
		fmt.Fprintf(&out, "| %s (*%s*) | [%s](%s) | %s | %s |\n", s.Name, s.Scientific, cell.Replace(s.Article), link, cell.Replace(s.Picture.Maker), s.Picture.Licence)
	}
	return out.String()
}
