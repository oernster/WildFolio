package sources

import (
	"fmt"
	"strings"

	"remarkablepro-common/infrastructure/freepicture"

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

`

// Files are the names of the Wikimedia Commons files the pictures are of, by
// species' key.
type Files map[int]string

// FilesList is where Files are kept, among the lists rather than in the guide,
// so the app never holds them.
const FilesList = "pictures.json"

// Credits are what the guide is made of and who by, as SOURCES.md says it.
func Credits(g *domain.Guide, files Files) string {
	var out strings.Builder
	fmt.Fprintf(&out, creditsHead, strings.Replace(years, ",", " to ", 1))
	for _, d := range g.Datasets {
		fmt.Fprintf(&out, "- %s\n", freepicture.Cell(d))
	}
	out.WriteString(creditsRest)
	fmt.Fprintf(&out, freepicture.Head, "Species")
	for _, s := range g.Species {
		what := fmt.Sprintf("%s (*%s*)", s.Name, s.Scientific)
		out.WriteString(freepicture.Credit(what, s.Article, s.Revision, files[s.Key], s.Picture.Maker, s.Picture.Licence))
	}
	return out.String()
}
