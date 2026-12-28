package application

import (
	"fmt"
	"strings"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"

	"wildfolio/internal/domain"
)

// What the pages say.
const (
	Subtitle = "Discover the living world around you"
	// FrontCredit credits what the front page shows; WordsCredit the words of
	// a species' page.
	FrontCredit = "Seasons: GBIF records, 2005 to 2025. Words: Wikipedia, CC BY-SA 4.0. Pictures: see each species."
	WordsCredit = "Words: Wikipedia, \u201c%s\u201d, CC BY-SA 4.0."
	// GuessCredit is at the foot of Identify.
	GuessCredit = "A possible match is not a certain one: this guide holds only some of the species living here."

	// NotFood is on every page about something people pick (FR-022).
	NotFood = "Never eat a wild plant or fungus on the strength of this guide."

	NotRecorded = "not recorded"
	// LongDate is how a day is written, in the time package's form.
	LongDate = "2 January 2006"

	allYear    = "Recorded all year"
	inFlower   = "In flower"
	mostSeen   = "Most recorded"
	atTimes    = mostSeen + " at times"
	onAndOff   = atTimes + ", %s to %s"
	fewMonths  = "Too few records in %s in some months: these are for the whole United Kingdom."
	fewRecords = "Too few records in %s %s: these are for the whole United Kingdom."
	besideForm = "Beside all %s recorded in the same month."
	pictureBy  = "Picture: %s, %s"
	lastSeen   = "Last seen %s"
	noneFound  = "No species has a word starting with %s."

	shortName = 3 // letters of a month cut short
)

// The titles of the screens and of what they ask.
const (
	YearTitle     = "The year"
	FindTitle     = "Find a species"
	PickTitle     = "Which species was it?"
	IdentifyTitle = "What did you see?"
	HabitatsTitle = "Habitats"
	CompareTitle  = "Side by side"
	SightingTitle = "Sighting"
	RegionTitle   = "Show records from"
	CopyTitle     = "Save a copy of the journal"
	RemoveYes     = "Yes, remove it"

	// CopyWithPlaces is the place among CopyChoices of the copy with places.
	CopyWithPlaces = 1
)

// CopyChoices are the copies there are (FR-038).
var CopyChoices = [2]string{"Without places", CopyWithPlaces: "With places"}

// YearNotes say what the bars of a year mean (FR-016).
var YearNotes = [2]string{
	"When people record it (2005 to 2025), not how many there are.",
	"Tall: 1.5 times its average month or more. Records: GBIF.",
}

// groupNames are the groups' names as the tiles have them.
var groupNames = map[domain.Group]string{
	domain.Birds: "Birds", domain.Mammals: "Mammals", domain.Herps: "Frogs, snakes", domain.Invertebrates: "Invertebrates",
	domain.Flowers: "Flowers", domain.Trees: "Trees, shrubs", domain.Ferns: "Ferns", domain.Mosses: "Mosses",
	domain.Fungi: "Fungi", domain.Lichens: "Lichens", domain.Seashore: "Seashore",
}

// AnyName is the tile beside the groups' that opens a species by chance.
const AnyName = "Any species"

// GroupName is what a group is called.
func GroupName(g domain.Group) string { return groupNames[g] }

var regionNames = [domain.Regions]string{
	domain.UnitedKingdom: "United Kingdom", domain.England: "England", domain.Scotland: "Scotland",
	domain.Wales: "Wales", domain.NorthernIreland: "Northern Ireland",
}

// RegionNames are the regions in their order.
func RegionNames() []string { return regionNames[:] }

// HabitatName is what a habitat is called in full; a species' page and the
// questions have it shorter.
func HabitatName(h domain.Habitat) string {
	switch h {
	case domain.Gardens:
		return "gardens and towns"
	case domain.Moor:
		return "mountain and moor"
	}
	return string(h)
}

// Capital is s with its first letter a capital.
func Capital(s string) string {
	if s == "" {
		return s
	}
	return text.Capital(s)
}

// MonthName is a month's name.
func MonthName(m domain.Month) string { return time.Month(m + 1).String() }

func monthShort(m domain.Month) string { return MonthName(m)[:shortName] }

// Said is a line in full with a Short one for where that is too long and a
// Least for where even that is; empty where nothing less would do.
type Said struct{ Full, Short, Least string }

// when is what is said of some months: "November to February", else "in
// December" or "in December and February to April".
func when(months domain.Months) Said {
	runs := months.Runs()
	say := func(name func(domain.Month) string) string {
		var parts []string
		for _, r := range runs {
			if r.First == r.Last {
				parts = append(parts, name(r.First))
			} else {
				parts = append(parts, name(r.First)+" to "+name(r.Last))
			}
		}
		if len(runs) == 1 && runs[0].First != runs[0].Last {
			return parts[0]
		}
		return "in " + atlas.InARow(parts)
	}
	return Said{Full: say(MonthName), Short: say(monthShort)}
}

func (s Said) after(word string) Said {
	return Said{Full: word + " " + s.Full, Short: word + " " + s.Short}
}

// why is the reason a species is shown in month m (FR-007): only the Plant
// Atlas says that something is in flower.
func why(s domain.Species, year domain.Season, m domain.Month) Said {
	every := domain.Span(0, domain.Year-1)
	switch peaks := year.Peaks(); {
	case s.Flowering[m] && s.Flowering == every:
		return Said{Full: inFlower + " all year", Short: inFlower + " all year"}
	case s.Flowering[m]:
		return when(s.Flowering).after(inFlower)
	case peaks.Any():
		said := when(peaks).after(mostSeen)
		switch runs := peaks.Runs(); len(runs) {
		case 1:
		case 2:
			said.Least = strings.TrimPrefix(when(peaks).Short, "in ")
			said.Short = mostSeen + " " + said.Least
		default:
			said.Least = atTimes
			said.Short = fmt.Sprintf(onAndOff, monthShort(runs[0].First), monthShort(runs[len(runs)-1].Last))
		}
		return said
	}
	return Said{Full: allYear, Short: allYear}
}

// borrowed says which months of a year are the United Kingdom's (FR-011);
// nothing when none is.
func borrowed(year domain.Season, r domain.Region) Said {
	if !year.Borrowed.Any() {
		return Said{}
	}
	at := when(year.Borrowed)
	if !strings.HasPrefix(at.Full, "in ") {
		at = at.after("from")
	}
	return Said{
		Full: fmt.Sprintf(fewRecords, regionNames[r], at.Full), Short: fmt.Sprintf(fewRecords, regionNames[r], at.Short),
		Least: fmt.Sprintf(fewMonths, regionNames[r]),
	}
}
