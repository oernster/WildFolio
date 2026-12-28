# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the front page ([landscape](LAYOUT-MOCKUP.svg), [portrait](PORTRAIT-MOCKUP.svg)),
a species ([landscape](LAYOUT-SPECIES-MOCKUP.svg),
[portrait](PORTRAIT-SPECIES-MOCKUP.svg)), Identify
([landscape](LAYOUT-IDENTIFY-MOCKUP.svg), [portrait](PORTRAIT-IDENTIFY-MOCKUP.svg)),
a notebook ([landscape](LAYOUT-NOTEBOOK-MOCKUP.svg),
[portrait](PORTRAIT-NOTEBOOK-MOCKUP.svg)) and its pens
([landscape](LAYOUT-PENS-MOCKUP.svg), [portrait](PORTRAIT-PENS-MOCKUP.svg)), where a
species is recorded ([landscape](LAYOUT-WHERE-MOCKUP.svg),
[portrait](PORTRAIT-WHERE-MOCKUP.svg)), the bookmarks
([landscape](LAYOUT-BOOKMARKS-MOCKUP.svg), [portrait](PORTRAIT-BOOKMARKS-MOCKUP.svg)) and
the groups to choose from ([landscape](LAYOUT-GROUPS-MOCKUP.svg),
[portrait](PORTRAIT-GROUPS-MOCKUP.svg)). The ferns, mosses and lichens have mock-ups of
their own, named after them.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike; the commands never reach the domain | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every sentence in the guide is word for word in the revision of the article it names | `internal/infrastructure/sources/make_test.go` (`TestWhatStopsASpecies`) |
| I-7 | Every picture may be passed on, names its maker and is shown whole | the same test; `internal/ui/paint/paint_test.go` (`TestPicturesKeepTheirShape`) |
| I-8 | The guide built in is the one the lists make; SOURCES.md credits exactly that | `internal/infrastructure/guide/guide_test.go` (`TestTheGuideIsThatOfTheLists`, `TestTheCreditsAreThoseOfTheGuide`) |
| I-9 | The guide holds no place finer than a nation, the counts by country included | `guide_test.go` (`TestTheGuideKnowsNoPlaces`) |
| I-10 | Nothing is told of as food for the groups people pick | `guide_test.go` (`TestEverySpeciesIsWhole`) |
| I-11 | Every page the guide can show says all of its words; no two places to tap overlap | `tests/fit` |
| I-12 | An article that comes once the reader has moved on never takes the screen | `internal/ui/app/journal_test.go` (`TestAnArticleComesLate`) |
| I-13 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | `journal_test.go` (`TestAFaultIsAScreen`) |
| I-14 | Every screen draws exactly as its golden image | `cmd/screenshot/main_test.go` |
| I-15 | A notebook drawn again part by part is the one drawn whole | the shared `ui/writing` tests (`TestPartsMakeTheWhole`) |
| I-16 | Ink is laid down in its own colour alone, with no smoothed edges, a shader's apart | the same tests (`TestInkIsSolid`) |
| I-17 | Ink that cannot be saved stays on the page and is said to be unsaved | `internal/ui/app/notebook_test.go` (`TestInkThatCannotBeSaved`) |
| I-18 | A box drawn again part by part is the one drawn whole; nothing is drawn past its edge | `internal/ui/paint/boxes_test.go` (`TestABoxPartByPartIsTheWhole`) |
| I-19 | Writing under way in a box is never lost to a tap or a turn | `internal/ui/app/boxes_test.go` (`TestThePenBesideTheBoxes`) |
| I-20 | A bookmark that cannot be saved is never shown as kept | `internal/application/bookmarks_test.go` (`TestABookmarkThatCannotBeSaved`) |
| I-21 | A fern is never said to flower | `guide_test.go` (`TestWhereTheSpeciesAre`); `bookmarks_test.go` (`TestWhatAYearIsBeside`) |

## 2. Layers

```
internal/domain             the rules: Guide and its Species; the year of a species and
                            its highlights; the front page; the questions of a group and
                            what agrees with the answers; a species by chance; a Sighting
internal/application        what the app does: Desk (the month, the region, the lists,
                            comparing, where a species is recorded, the bookmarks, the
                            journal, the notebook of each sighting) and every word a page
                            shows
internal/infrastructure/
  guide                     the guide built in: guide.json, where.txt (the counts by
                            country) and one picture a species
  sources                   the lists, GBIF, Kew's checklist, the Plant Atlas and
                            Wikipedia made into that guide; SOURCES.md
  journal                   the sightings with what is written in their boxes, one file
internal/ui/
  theme                     each group's look and the shades of the maps, from the shared
                            hues
  layout                    where everything sits in each layout; the type sizes
  paint                     each screen, with the places on it that answer a tap
  app                       the run loop
  shot                      one of each screen in both layouts
cmd/wildfolio               the composition root
cmd/packguide               makes the guide and SOURCES.md from the lists and sources
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
species/                    the list of species, a text file a group; peers.txt;
                            countries.txt, the countries with Kew's areas in each;
                            pictures.json, each picture's file name, never in the app
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    the small made-up guide the tests share
tests/structural            the shared guards over this tree
tests/fit                   every page of the real guide laid out
tests/speed                 the screens timed, run on the tablet
```

## 3. How it runs

### 3.1 From the lists to the guide

A species is written by hand in `species/`: its names, GBIF's key, its article at a
revision and the sentences to show, each with the answers it gives to its group's
questions. `cmd/packguide` then does the rest and stops at the first list, name,
sentence or picture that is wrong:

1. GBIF must match the scientific name exactly, as an accepted species, to the key
   written.
2. Every sentence must be in that revision of the article.
3. The article's picture must be under CC0, in the public domain, CC BY or
   CC BY-SA, with a named maker. It is scaled to fit 960 by 600 and encoded
   afresh, which leaves out what the camera wrote.
4. GBIF counts the records of each month in the United Kingdom and its four
   nations. Only the counts are asked for, never a record.
5. The Plant Atlas gives the months of flowering and leaf. Its file is checked
   against the SHA-256 written in the code. For a fern the first are its spores.
6. GBIF counts the records of each country, fossils and what is grown or kept left out.
   A country not in `species/countries.txt` stops the guide.
7. Kew's checklist, asked through GBIF, says where a plant was introduced. Its areas are
   not countries. A plant is marked in a country only when every area there that lists it
   says introduced, so one brought to a part of its own country is not marked.

The guide is built into the binary and comes to about 50 MB, nearly all of it pictures.
The system reads it in as pages ask for it, so it is counted apart from what the app holds; `cmd/wildfolio` tells the runtime to hold no more than 120 MB.

### 3.2 When a species is worth looking for

People record far more in some months than in others. So a species' records in a
month are divided by those of its peers, such as all birds, then by the average of
its own twelve months. A figure of 1 is an ordinary month; 1.5 or more is a peak.

A month with fewer than 1,000 records of the peers says nothing: it is borrowed
from the whole United Kingdom, which the page says, else shown as a question mark.

### 3.3 Naming what was seen

An answer keeps every species that agrees with it and every species whose article
does not say. Those that agree on most come first. A species that is not known to
agree is said to be so; it is never ruled out by a gap in its article.

### 3.4 Where a species is recorded

The maps are the shared module's countries. GBIF counts some lands apart from the
country that governs them, such as French Guiana, Svalbard and Christmas Island. The
outlines join those, so `Outlines.Apart` parts them again; without it a species recorded in
France alone would colour a piece of South America.

What the map cannot say it leaves plain:

- Somaliland has no letters of its own. GBIF counts it with Somalia, so it is shaded as
  Somalia is. Northern Cyprus is shaded as Cyprus in the same way.
- The Siachen Glacier is claimed by two countries and has no letters. It stays white and
  a tap on it says nothing.
- The Ashmore and Cartier Islands carry Australia's letters, so they are shaded as
  Australia is and named so.
- A country too small for the outlines, such as Gibraltar, is in the list alone.

A tap names the country under it. At sea it finds one with records close by, for the
small islands. The page never says that a species lives somewhere or does not: a record can
be a stray and a gap can mean that nobody looked.

### 3.5 The loop

One goroutine, `app.Run`, owns the desk and the screen. It keeps a stack of views,
one for each screen opened; Back takes the top one off. Each view draws itself in
the layout the tablet is held in. The frame comes with the places on it that answer
a tap, so what is drawn and what answers cannot differ.

An article is fetched beside the loop, the tablet held awake until it ends.

### 3.6 Writing with the pen

The notebook is the shared module's: `writing.Pad` runs it until it is left. It is drawn
whole when it opens or the tablet turns. After that only parts of its frame are drawn: the
pad takes a movement of the pen with all that wait behind it, `notebook.Notebook` answers
the box of the page that is now different and `writing.Painter` draws that box again, paper
first, then each stroke that meets it. AppLoad is asked to show only that part.

A page has a size of its own, 1620 by 1890, which is the room it has in portrait.
Landscape shows half of it at a time, a third larger. Points are kept with the width
the line has there, so a stroke never changes when it is drawn again.

The marker's own device gives pressure and tilt, which AppLoad does not pass on. If it
cannot be read, then every pen writes as if pressed half way.

A change is saved three seconds later beside the loop, else as the page or the
notebook is left. Undo keeps whole books; they share the strokes they have in common.

The ultra fast mode left bits of ink behind when it was told of every movement. Ink
being taken off is told to the screen a few times a second rather than at every
movement, so that each spot is left to finish turning white. The eraser answers where it
passed rather than where ink was: the screen can still show a trace of ink that has gone. Ink
taken off within 150 ms of being drawn left a faint line that drawing the page again did
not clear, so a loop and what is dragged stay longer first. No full refresh is asked for:
with one, rubbing out left faint marks that it does not leave without.

While the notebook is open the pen writes and AppLoad is in its ultra fast mode. A
question or the menu gives the pen back its taps until it closes.

The boxes of a sighting are written in with the same `notebook.Notebook`, one page
with one pen, opened as the pen comes down and put into the sighting as it lifts. A box
has units of its own, the same both ways up, so turning the tablet only changes the
scale. The ultra fast mode starts with the first stroke there and ends before the page is
next drawn whole, which shows its colours.

### 3.7 What is kept

| File | Holds |
|---|---|
| `~/.config/wildfolio/state.json` | the region last chosen, the pens as they were last left, the keys of the species bookmarked |
| `~/.config/wildfolio/journal.json` | the journal, with what is written in its boxes |
| `~/.config/wildfolio/notebooks/` | one file a sighting, named by its number |
| `~/wildfolio-journal.csv` | the journal's copy, when asked for |
| `~/.cache/wildfolio/articles/` | one file an article, with an index |
| `~/.cache/wildfolio/pictures/` | each article's pictures as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space.
A journal or a notebook that cannot be read is moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/article`, `application/reading`, `infrastructure/shelf`, `ui/reader` | fetching, keeping and showing a Wikipedia article |
| `domain/letters`, `ui/keys` | finding by the first letters of a word; the keys on the glass |
| `infrastructure/launch`, `statefile`, `atomic`, `awake`, `genicon` | the start, the files kept, staying awake while fetching, the launcher icon |
| `infrastructure/wikipedia`, `picture`, `pace`, `webjson`, `answers` | what `cmd/packguide` asks the sources with; their answers kept between runs |
| `infrastructure/freepicture`, `ui/album` | which pictures may be built in, with their credits; showing them |
| `domain/countries`, `domain/geography`, `infrastructure/countries`, `application/atlas`, `ui/plot` | the countries of the maps, drawn, shaded, tapped and marked |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `infrastructure/marker` | the pen's pressure and tilt |
| `domain/ink`, `application/notebook`, `infrastructure/notebooks`, `strokes`, `ui/writing` | the notebook: strokes, tools, undo, saving, the page written on and its loop |
| `domain/dates`, `application/journal`, `infrastructure/table` | a sighting's date; keeping, changing and removing sightings with their notebooks; the journal's copy |
| `ui/scrawl` | the sample writing in the pictures |
| `ui/canvas`, `ui/theme` | drawing, the pure hues |
| `ui/spots` | the places on a frame that answer a tap, recorded as they are drawn |
| `ui/screens` | the menu, About, Licence, messages, the controls along the foot, buttons and arrows |
| `testkit`, `archtest` | golden images, the fake screen, the stand-in Wikipedia, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Where the guide lives | built into the binary | a database, packs to download | a field guide is used where there is no network; nothing to install or go missing |
| Seasons | shares of the peers' records | raw counts | raw counts call every insect a summer one, because more people look then |
| Features of a species | sentences chosen by a person, checked by a machine | read out of articles by a program | some articles hold garbled sentences; a person sees it |
| Articles | pinned to a revision | the newest | an edit elsewhere cannot change what the guide says |
| A gap in an article | keeps the species in the list | rules it out | the guide must not hide a species for want of a sentence |
| Pictures | shown whole | cropped to fill their space | a crop can cut off the feature to look for |
| Ink on the screen | solid pixels, parts redrawn from the strokes | smoothed edges; a picture drawn over | the panel shows mixed shades as grey; erasing and undoing need what lies beneath |
| The pen's refresh | AppLoad's ultra fast mode | its other four | chosen by hand on the tablet, all five side by side |
| Handwriting to text | not offered | a recogniser | none was found that is free, works offline and is written in Go |
| Taps | answered from the places the frame was drawn with | a second table of places | the two could drift apart |
| Rare species | no place finer than a nation, anywhere | maps with the finest places blurred | what is not held cannot leak |
| Maps | countries shaded by their number of records | areas of where a species lives | records are counted and free to use; an area is a claim no free source makes for all of them |
| A species by chance | the domain is given its numbers from outside | a random source of its own | I-2: a test can choose what comes |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
