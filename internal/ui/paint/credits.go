package paint

import (
	"fmt"

	"remarkablepro-common/ui/screens"

	"wildfolio/internal/domain"
)

// Credits are what About says the guide ships from others (FR-041).
func Credits(g *domain.Guide) []screens.Credit {
	return []screens.Credit{
		{Project: fmt.Sprintf("Records of when species are seen: GBIF.org and the %d largest of its sources", len(g.Datasets)), Terms: "CC0 and CC BY 4.0; named in the project's SOURCES.md"},
		{Project: "Flowering and leaf months: Plant Atlas 2020, BSBI", Terms: "CC BY 4.0"},
		{Project: "Words: Wikipedia, each article named on its page", Terms: "CC BY-SA 4.0"},
		{Project: "Pictures: Wikimedia Commons, each maker named on its page", Terms: "The licence named beside each"},
	}
}
