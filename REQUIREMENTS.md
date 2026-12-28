# WildFolio: Requirements

## 1. Introduction

### 1.1 Purpose

A field guide to the wildlife of the United Kingdom for the reMarkable Paper Pro.
It shows which species people record in each month, helps the reader put a name to
what they saw and keeps a private journal of it, with no network needed.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

In scope for version 1: a front page for the month, eleven groups of species, a page
for each species, its year month by month, the countries it is recorded in, habitats,
bookmarks, a species by chance, finding a species by name,
narrowing down a sighting by what was seen, comparing species, a private journal
written in by hand
and the Wikipedia article of a species, as an application launched from AppLoad.

It holds about five upright pages of most groups, over 400 species. Reptiles and amphibians
have few kinds; ferns, mosses and lichens have the 90 whose article, picture and records
passed every rule here.

Won't this time (later versions):

- Maps of the areas a species lives in: no free source makes that claim for all of them.
- Other countries, separate packs of species and downloads of newer ones.
- Conservation status, which differs by authority, place and year.
- Pictures in the journal.

Out of scope (decided, not deferred):

- Anything about eating a wild plant or fungus.
- A place finer than a nation for any species, in the guide or the files behind it.
- A name given as certain, a percentage of confidence or identification by camera.
- Text written or summarised by AI.
- Accounts, sharing online, adverts and finding out where the tablet is.
- Choosing the layout by hand: it follows the way the tablet is held (FR-042).
- Any change to the reMarkable system partition made by this application.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Guide | The species, words, pictures and counts built into the application |
| Group | One of eleven: birds, mammals, reptiles and amphibians, invertebrates, flowers, trees and shrubs, ferns, mosses, fungi, lichens, seashore |
| Region | The United Kingdom, England, Scotland, Wales or Northern Ireland |
| Record | One person's report of a species on a date, in GBIF |
| Peers | The larger class of living things a species' records are measured against: a bird's are all birds |
| Share | A species' records in a month divided by its peers' records in that month |
| Season figure | A month's share divided by the average of the species' twelve monthly shares |
| Peak month | A month whose season figure is at least 1.5 |
| Country | A country or territory with its own two letters at GBIF |
| Recorded in | GBIF holds at least one record from that country that passes DATA-007 |
| Introduced | Kew's checklist says so for every area of that country that lists the plant |
| Kept | Said of a species with a bookmark |
| Highlight | A species worth looking for in the month shown (FR-004) |
| Feature | Something seen, such as a size, a colour or a shape, recorded for a species with the sentence it comes from |
| Sighting | One entry in the journal |
| Notebook | The handwritten pages of one sighting |
| Box | Where a sighting's number seen or its place is written with the pen or typed |
| Stroke | One line of ink, from the pen touching the page to its lifting |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- GBIF, the Global Biodiversity Information Facility: <https://www.gbif.org>
- Plant Atlas 2020, flowering and leafing months:
  <https://zenodo.org/records/11092846>
- The World Checklist of Vascular Plants, Royal Botanic Gardens, Kew:
  <https://doi.org/10.48580/d4nz>
- Natural Earth, the outlines of the countries: <https://www.naturalearthdata.com>
- CurioVault: REQUIREMENTS.md, whose front page and article reader this follows
- InkEpoch: REQUIREMENTS.md, whose search by letters this follows
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)
- LAYOUT-MOCKUP.svg and PORTRAIT-MOCKUP.svg, the front page in each layout;
  LAYOUT-SPECIES-MOCKUP.svg and PORTRAIT-SPECIES-MOCKUP.svg, a species;
  LAYOUT-IDENTIFY-MOCKUP.svg and PORTRAIT-IDENTIFY-MOCKUP.svg, naming a sighting;
  LAYOUT-NOTEBOOK-MOCKUP.svg and PORTRAIT-NOTEBOOK-MOCKUP.svg, a written page with
  something circled; LAYOUT-PENS-MOCKUP.svg and PORTRAIT-PENS-MOCKUP.svg, the pens;
  LAYOUT-SIGHTING-MOCKUP.svg and PORTRAIT-SIGHTING-MOCKUP.svg, a sighting's boxes;
  LAYOUT-JOURNAL-MOCKUP.svg and PORTRAIT-JOURNAL-MOCKUP.svg, the journal with what was
  written in them;
  LAYOUT-WHERE-MOCKUP.svg and PORTRAIT-WHERE-MOCKUP.svg, where a species is recorded, with a
  plant's and a fern's beside them; LAYOUT-BOOKMARKS-MOCKUP.svg and
  PORTRAIT-BOOKMARKS-MOCKUP.svg, the bookmarks; LAYOUT-GROUPS-MOCKUP.svg and
  PORTRAIT-GROUPS-MOCKUP.svg, the groups; the page, list and questions of the ferns, mosses
  and lichens under their own names
- reMarkable's descriptions of its notebooks: writing tools, selection tool, eraser with
  undo and redo, layers and templates, under <https://support.remarkable.com/s/>

## 2. Overall description

### 2.1 Product perspective

A fifth AppLoad application beside InkBoard, Inkquirer, CurioVault and InkEpoch,
sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi,
one 1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code
on connecting and on every turn.

The sources, measured on 2026-12-22:

| What | What was measured |
|---|---|
| GBIF, reach | 16 of 16 sample species matched by exact name. UK records from 2005 to 2025 under CC0 or CC BY: 3,715 for the common limpet to 1,445,848 for the robin |
| GBIF, effort | Peers' records vary by month: 51,440 of insects in December against 4,657,279 in July. Raw counts would call every insect a summer one |
| GBIF, season figures | Of 44 sample species, December's highest are winter moth 8.0, mistletoe 3.3, waxwing 3.0, velvet shank 2.8, fieldfare 2.7 and redwing 2.5. Swallow, cuckoo and common blue are 0.0 |
| GBIF, thin months | 512 records of amphibians in all Decembers together; they gave the smooth newt a figure of 1.6 from 93 records |
| Plant Atlas 2020 | CC BY 4.0; first and last month of flowering and of leaf for 3,497 plants |
| Wikipedia, pictures | 30 of 30 sample species have a main picture, each CC0, in the public domain, CC BY or CC BY-SA |
| Wikipedia, words | Sizes, colours and marks are given in sentences. Some are garbled: the bullfinch's says its "flight feathers and has a short stocky bill are black" |
| Looks of a species | No open list of colours and shapes was found |

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named
  "WildFolio"; its folder is `/home/root/xovi/exthome/appload/wildfolio`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a
  `replace` directive to the sibling folder; a piece a second app needs moves there
  rather than being copied. InkEpoch's letter keys move there for FR-018.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100%
  coverage. Go only, with no cgo.
- C-7: The guide is built into the application. A command run by the maintainer
  makes it from the list of species kept in the repository and the sources in 2.3.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Photographs of species are clear enough on the panel to tell them apart | The user, on the tablet | The first build shown on the tablet |
| A-2 | Most species have sentences on Wikipedia for at least a size, a colour and a habitat | The maintainer, on each batch of species | With each batch |
| A-3 | An application holding its pictures starts within NFR-START-001 | A timing run on the tablet | The first build shown on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't.

### 3.1 Functional requirements

#### The month

**FR-001 Front page** (Must)
When WildFolio starts, it shall show the front page for the month of the tablet's
date in the region last chosen, else the United Kingdom.
Acceptance: started on 22 December, it is headed "December".

**FR-002 Masthead** (Must)
WildFolio shall show at the top of the front page the app icon at the left, its name
and "Discover the living world around you" in the middle, then a line with the
month between two arrows and the region.
Acceptance: inspection of the golden images; no two parts touch.

**FR-003 Groups on the front page** (Must)
WildFolio shall show the eleven groups on the front page, each with its sign, its
colour and its name; a tap on one opens its list (FR-014). The twelfth tile is "Any
species" (FR-083).
Acceptance: a tap on Birds opens the list of birds.

**FR-004 Highlights** (Must)
WildFolio shall count a species as a highlight of a month in a region when either
the Plant Atlas has it flowering in that month or the month is a peak month in
which it has at least 20 records and its peers at least 1,000. The months of a fern's
spores make no highlight.
Acceptance: with the counts in 2.3, winter moth and waxwing are highlights of
December; swallow is not; nor is smooth newt, whose peers have 512 records.

**FR-005 Choosing what to show** (Must)
WildFolio shall show highlights on the front page, one leading, three as cards and the
rest as lines, seven in all in landscape and eight in portrait, taking one from every group that has one before a second from any.
The next highlight in the month's order leads on each day of the month.
Acceptance: the same date gives the same page after a restart; no species leads
twice in a month until every highlight has led.

**FR-006 Too few highlights** (Must; the failure path of FR-005)
If a month in a region has fewer than eight highlights, then WildFolio shall fill
the rest with species that have records there in that month, those with the highest
season figures first.
Acceptance: a guide with three highlights shows eight species in portrait.

**FR-007 Why it is shown** (Must)
WildFolio shall say beside each species on the front page why it is there: "In flower
March to May" from the Plant Atlas, "Most recorded November to February" from its
peak months or "Recorded all year" where it has none. Peak months that are not together
are joined by "and"; months are shortened to three letters where the line is too long.
Acceptance: waxwing says "Most recorded November to February"; no page says a
species is in flower, breeding or migrating from records alone.

**FR-008 Another month** (Must)
When the reader taps an arrow beside the month, WildFolio shall show the front page
of the month before or after, December being followed by January.
Acceptance: from December the later arrow shows January.

**FR-009 The year** (Must)
When the reader taps the month's name, WildFolio shall show the twelve months, each
with the names of its first three highlights; a tap on one shows its front page.
Acceptance: a tap on June shows June's front page.

**FR-010 Region** (Must)
When the reader taps the region, WildFolio shall offer the five regions; choosing
one shows the front page for it and is remembered.
Acceptance: Scotland is still chosen after a restart.

**FR-011 Region with too few records** (Must; the failure path of FR-010)
If a species' peers have fewer than 1,000 records in a month in the region chosen,
then WildFolio shall use the United Kingdom's figure for that month and say so on
the species' page.
Acceptance: the page says "Too few records in Wales in December: these are for the
whole United Kingdom."
Where naming the months would not fit, it says "in some months".

#### Species

**FR-012 Page of a species** (Must)
When the reader taps a species, WildFolio shall show its picture with its maker and
licence, its common and scientific names, its group, an opening from Wikipedia, what
to look for (FR-013), its habitats and its year (FR-015). Every picture of a species, on
every screen, is shown whole: a crop can cut off the very feature to look for.
Acceptance: golden images of a bird and a flower in both layouts; a test that a wide
and a tall picture keep their shape.

**FR-013 What to look for** (Must)
WildFolio shall list on a species' page the sentences its features come from, word
for word.
Acceptance: each sentence shown is in the revision of the article the guide names.

**FR-014 List of a group** (Must)
WildFolio shall list a group's species by common name, each with its picture, both
names and its year (FR-015); a tap on one opens its page.
Acceptance: the list of birds holds every bird in the guide once.

**FR-015 The year of a species** (Must)
WildFolio shall draw a species' year as twelve bars under the months' initials: tall
for a peak month, middling for a season figure of at least 0.5, low for a smaller
one, a question mark where peers have fewer than 1,000 records in the United
Kingdom. A plant the Plant Atlas covers also has a row for the months it flowers and
one for those it is in leaf; for a fern the first is of its spores (FR-089).
Acceptance: waxwing is tall in January, February, November and December.

**FR-016 What the bars mean** (Must)
WildFolio shall say beneath a species' year on its page which years the records
cover and that the bars show when people record it rather than how many there are.
Acceptance: inspection of the golden images.

**FR-017 Habitats** (Must)
When the reader taps Habitats, WildFolio shall offer eight: woodland, grassland,
heath, fresh water, coast, gardens and towns, farmland, mountain and moor; choosing
one lists its species as FR-014 does, the month's highlights first.
Acceptance: a species recorded for two habitats is in both lists.

**FR-018 Find** (Must)
When the reader enters letters on the Find screen, WildFolio shall list the species
with a word starting with them in the common name, another common name or the
scientific name, whatever their accents.
Acceptance: "erith" lists the robin; "wax" lists the waxwing.

**FR-019 Nothing found** (Must; the failure path of FR-018)
If no species matches, then WildFolio shall say so and keep the letters.
Acceptance: "zzz" shows "No species has a word starting with zzz."

**FR-020 Read more** (Must)
When the reader taps "Read more" on a species' page, WildFolio shall show its
Wikipedia article in the reader CurioVault uses, with its credits at the end; it
shall keep the article with its pictures.
Acceptance: Back returns to the species; the article opens again with the network off.

**FR-021 Article that cannot be had** (Must; the failure path of FR-020)
If the article is not kept and cannot be fetched, then WildFolio shall say on the
species' page whether Wi-Fi is needed or Wikipedia is busy.
Acceptance: with the network off, the page stays and says Wi-Fi is needed.

**FR-022 Not for eating** (Must)
WildFolio shall say on the page of each flower, tree, shrub, fern, moss, fungus and lichen
and on each Identify screen for those groups: "Never eat a wild plant or fungus on the strength
of this guide."
Acceptance: inspection of the golden images; a test that no built-in sentence uses a
word about eating these species.

#### Naming what was seen

**FR-023 Identify** (Must)
When the reader taps Identify and chooses a group, WildFolio shall show that group's
questions, at most four, each with its choices and "Any" chosen, beside the possible
matches.
Acceptance: birds ask for size, colours and place; the golden images.

**FR-024 Narrowing down** (Must)
When the reader makes a choice, WildFolio shall list the species of the group whose
features agree with every choice made, those agreeing on most first, then the
month's highlights first.
Acceptance: red leaves the redwing in the list and takes the blue tit out.

**FR-025 A feature not recorded** (Must)
If a species has no feature recorded for a question answered, then WildFolio shall
keep it in the list below those that agree and say what is not known.
Acceptance: a species with no size recorded stays when a size is chosen and says
"size not recorded".

**FR-026 Why it matches** (Must)
WildFolio shall say beneath each possible match which choices it agrees with, under
the heading "Possible matches".
Acceptance: the word "identified" is on no screen.

**FR-027 No match** (Must; the failure path of FR-024)
If no species agrees, then WildFolio shall say so, say that the guide does not hold
every species and offer to clear the last choice.
Acceptance: the words are on the golden image.

**FR-028 Compare** (Must)
When the reader marks two or three possible matches and taps Compare, WildFolio
shall show them side by side: picture, names, year and each question's answer, with
"not recorded" where there is none.
Acceptance: golden images of two and of three species in both layouts.

**FR-029 Compare from a species** (Should)
WildFolio shall offer on a species' page to compare it with the two species of its
group that share the most features with it.
Acceptance: the two are the same on every visit.

#### The journal

**FR-030 I saw this** (Must)
When the reader taps "I saw this" on a species' page, WildFolio shall show a new
sighting of it with today's date, a count of one and "Sure" chosen, to change and
to save.
Acceptance: two taps from a species' page add a sighting.

**FR-031 Seen but not named** (Must)
WildFolio shall let the reader add a sighting with no species from the journal.
Acceptance: it is listed as "Not named".

**FR-032 What a sighting holds** (Must)
WildFolio shall let the reader set a sighting's species, date, "Sure" or "Not sure",
number seen, place and note. The number and the place each have a box to write in with
the pen (FR-069); typed, the number is from 1 to 999. A typed place and a typed note
are up to 200 letters each. The number, the place and the note may be left empty.
Acceptance: each is as entered after a restart, handwriting included; a journal saved
before there were boxes reads as it did.

**FR-033 Date in the future** (Must; the failure path of FR-032)
If the date is later than the tablet's, then WildFolio shall not save the sighting
and shall say why.
Acceptance: tomorrow's date shows the words.

**FR-034 Journal** (Must)
When the reader taps Journal, WildFolio shall list the sightings, the latest first,
under the number of different species named; a tap on one opens it to change. A typed
number is in words after the date. A number or a place written by hand is shown as it was
written, beside the date and made small enough to fit.
Acceptance: two sightings of a robin and one not named count as one species. With "14"
written and the sighting not sure, the row reads "22 December 2026, not sure" with the
handwritten 14 after it.

**FR-035 Seen before** (Should)
While a species has a sighting, WildFolio shall say on its page when it was last seen.
Acceptance: "Last seen 14 May 2026" on the robin's page.

**FR-036 Removing a sighting** (Must)
When the reader taps Remove on a sighting, WildFolio shall name it and ask before
removing it.
Acceptance: answering No leaves the journal as it was.

**FR-037 Journal not saved** (Must; the failure path of FR-030 to FR-036)
If the journal cannot be saved, then WildFolio shall say so, keep what was entered on
the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-038 A copy of the journal** (Should)
When the reader taps "Save a copy", WildFolio shall write the journal as a CSV file
under `/home/root` and say where it is. Places are left out unless the reader chooses
to include them. A number or a place written by hand reads "written by hand" there, since
handwriting is not turned into text.
Acceptance: the file has a line for each sighting; the word "place" is not in it
unless chosen; the count of one with "about 30" written reads "written by hand".

**FR-039 A newer guide keeps the journal** (Must)
If a species in the journal is not in the guide, then WildFolio shall show the names
the sighting was saved with.
Acceptance: a sighting of a species taken out of a test guide keeps its name.

#### Writing in the journal

Every sighting has a notebook of its own, written in with the pen. Its tools match
those of the tablet's own notebooks as reMarkable describes them (section 1.5).

**FR-050 Opening the notebook** (Must)
When the reader taps "Write with the pen" on a sighting, WildFolio shall show the page
of its notebook last shown, under the species' name and the date, with the tools along
the top. A sighting not saved yet is saved first; if it cannot be, then FR-037 applies.
The typed place and note of FR-032 stay beside it for the copy of the journal.
Acceptance: "Write with the pen" on a new sighting saves it and shows page 1 of 1, empty.

**FR-051 Ink follows the pen** (Must)
While the pen touches the page with a pen chosen, WildFolio shall draw its line as it
moves, redrawing only the part that changed. A finger never draws.
Acceptance: a test stroke of 200 points redraws no more of the page than the stroke
and its thickness cover; a finger's drag leaves the page as it was.

**FR-052 Pens** (Must)
WildFolio shall offer nine pens (ballpoint, fineliner, marker, pencil, mechanical
pencil, paintbrush, calligraphy, highlighter and shader), three thicknesses and ten
colours: black, grey, white, blue, red, green, yellow, cyan, magenta and orange. The
fineliner and mechanical pencil keep one width; the ballpoint, marker, pencil and
paintbrush change with pressure; the pencil widens with tilt; the calligraphy pen
changes with direction; the highlighter lies beneath other ink; the shader builds up
where strokes cross. The pen, thickness and colour last used are kept.
Acceptance: a golden image of one stroke of each; red marker is still chosen after a
restart.

**FR-053 Pressure not known** (Must; the failure path of FR-052)
If the pen's own device cannot be read, then WildFolio shall draw every pen at its
middle pressure and no tilt, take the pen's eraser end for its tip and log the reason
once.
Acceptance: with a device that refuses, a stroke is drawn and one line is logged.

**FR-054 Straight lines and shapes** (Should)
When the pen is held still for half a second at the end of a stroke, WildFolio shall
turn it into the line, triangle, rectangle or oval it is nearest; if it is near none,
then the stroke shall stay as drawn.
Acceptance: a wobbly line held becomes straight between its ends; the word "owl" held
stays as written.

**FR-055 Eraser** (Must)
WildFolio shall offer an eraser in three sizes that takes away only the ink it passes
over, "Erase what I circle" and "Erase the page". While the eraser end of the pen
touches the page, it shall erase whichever tool is chosen.
Acceptance: rubbing the middle of a line leaves its two ends as separate strokes;
Undo brings back an erased page.

**FR-056 Circling to select** (Must)
When the reader draws round ink with Select chosen, WildFolio shall select each stroke
with more than half its length inside and show a box round them with a square at each
corner and a circle above. If nothing is inside, then it shall select nothing.
Acceptance: circling "trill" in "a soft trill" selects that word's strokes only; a
circle on empty paper leaves no box.

**FR-057 Changing what is selected** (Must)
When the reader drags inside the box, a corner or the circle, WildFolio shall move,
resize or turn what is selected; a corner dragged past the opposite edge mirrors it. A
tap outside the box ends the selection; the next tap is that of FR-058.
Acceptance: a word dragged 100 px right has each point 100 px further right.

**FR-058 Copy, Cut, Delete and Paste** (Must)
WildFolio shall offer Copy, Cut and Delete beneath the box. While something is copied
or cut, WildFolio shall show a Paste button at the foot of the page in Select, on any
page of any sighting, until "Clear clipboard" is tapped or the app closes. Paste puts it
in the middle of what shows, else beside what is selected; a tap with the pen puts it
there. A pen that slips less than 40 units round no ink has tapped. What is pasted is
selected, so it can be dragged at once.
Acceptance: a word cut from a robin's page is pasted twice on a waxwing's with the
button, the second beside the first.

**FR-059 Undo and redo** (Must)
WildFolio shall undo and redo each stroke, erasing, change of a selection, paste, page
added or removed and change of layers or paper since the notebook was opened, at least the last 100, by button or by
a tap with two fingers to undo or three to redo. If there is nothing to undo, then the
button shall be grey and do nothing.
Acceptance: three strokes and three undos leave an empty page; three redos bring them
back.

**FR-060 Pages** (Must)
WildFolio shall turn between a notebook's pages and add one after the page shown.
When the reader taps Remove page, it shall ask first if the page has ink; the last page
left is emptied rather than removed.
Acceptance: No on a written page leaves it.

**FR-061 Layers** (Should)
WildFolio shall offer up to five layers on a page: add, choose, hide, show, move up,
move down, merge with the one beneath and delete, the last asking first if the layer
has ink. Ink goes on the layer chosen; writing on a hidden one shows it again.
Acceptance: ink on a second layer goes when it is hidden and comes back when shown.

**FR-062 Paper** (Should)
WildFolio shall offer lined, squared, dotted and plain paper for each page. No eraser
touches it. A new page takes the paper of the page before it; the first is lined.
Acceptance: erasing a lined page leaves its lines.

**FR-063 The page turned** (Must)
While the tablet is held in landscape, WildFolio shall show a half of the page at a
time, a third larger, with a button to the other half; the ink stays where it was on
the page.
Acceptance: a stroke written in landscape sits at the same place on the page in
portrait.

**FR-064 Kept as it is written** (Must)
WildFolio shall save a page within 5 seconds of the last change and whenever the
notebook, the page or the app is left.
Acceptance: the app stopped 6 seconds after a stroke still has it when opened again.

**FR-065 Not saved or not readable** (Must; the failure path of FR-064)
If a page cannot be saved, then WildFolio shall say so on the page and keep trying at
each change; Done then stays on the page once and leaves at a second tap. If a notebook
cannot be read, then it shall say so, keep its file under another name and start a new
one.
Acceptance: with the folder read-only the words show and the ink stays on the screen.

**FR-066 A sighting's notebook goes with it** (Must)
WildFolio shall say on the button of FR-036's question how many written pages a sighting has
and remove its notebook with it.
Acceptance: the button of the question reads "Remove it with its 2 written pages".

**FR-067 No marks left behind** (Must)
While ink is rubbed out, WildFolio shall tell the screen of it at most once in 120 ms.
Ink just drawn stays 250 ms before it is taken away, so a loop goes that long after the
pen lifts and what is dragged is shown at most that often. The eraser has every place it passes drawn again, ink there or not, then all
of them once more as the pen lifts. WildFolio shall never ask AppLoad for a full
refresh. Decision: none is needed. Rubbing out left faint marks with one and a clean
page without (seen on the tablet).
Acceptance: a rubber moved 150 times in 100 ms has the screen told once, then once more.
Rubbing clean paper has that paper drawn again. A loop still shows as the pen lifts and
is gone 250 ms later.

**FR-068 Fingers beside the pen** (Must)
While a notebook is open, WildFolio shall take a finger's tap on any button, even with
a hand resting on the screen, except within a quarter of a second of the pen moving. A
finger never draws.
Acceptance: with one touch held, a second finger's tap a second later counts as one.

**FR-069 A box to write in** (Must)
While a sighting is showing, WildFolio shall let the pen write in the boxes of its number
seen and its place, in black ballpoint; the pen's eraser end shall rub out there. Outside
the boxes the pen taps. A box holds writing or typing, whichever was done last: the first
stroke takes away what was typed. "Type" opens the keys, digits alone for the number;
leaving them with no number typed changes nothing. "Clear" empties the box. What is
written is saved with the sighting, by Save.
Acceptance: on a new sighting, whose box reads 1, writing 14 leaves the handwritten 14
alone; typing 3 then leaves 3 alone; Clear leaves the box empty; it saves empty. The page
turned to landscape shows the same writing.

Not offered: turning handwriting into typed text. The tablet's own notebooks use a
licensed recogniser; none was found that is free, works without a network and is
written in Go. A notebook is not in the copy of FR-038.

#### Where a species is recorded

**FR-070 Where** (Must)
When "Where" is tapped on a species' page, WildFolio shall show a map of the world with each
country shaded by its number of records of that species, a closer map of Europe and a list of the
countries.
Acceptance: Waxwing shows 62 countries, Sweden first with 348,078 records.

**FR-071 No record** (Must; the failure path of FR-070)
If a species has no country with a record, then its page shall not show "Where".
Acceptance: a test species with no counts has no such button and the others share its room.

**FR-072 Steps of shade** (Must)
WildFolio shall shade 1 to 9 records yellow, 10 to 999 orange and 1,000 or more red, leave the rest
white and show the key on the same page, with 1 to 9 named "Few".
Acceptance: Snowdrop in a country with 9 records is yellow; with 10 it is orange.

**FR-073 Honest words** (Must)
The page shall be headed "Where it is recorded" and shall say that these are records from 2005 to
2025, not how many there are and that some may be strays or mistakes. No page shall say from these
counts that a species lives in a country, is native to it or is absent from it.
Acceptance: a test over the page's words for every species finds none of "lives", "native" and
"absent".

**FR-074 The list** (Must)
WildFolio shall list every country with a record, most records first and by name where equal, with
its shade and its number; the arrows turn its pages. A number of a million or more is given in
millions to one place.
Acceptance: every page of the list is laid out for every species with no word cut.

**FR-075 Introduced** (Should)
Where Kew's checklist calls a plant introduced in a listed country, WildFolio shall mark that
country with a black diamond and give the diamond's meaning, the source and the number of such
countries on the page.
Acceptance: Snowdrop has thirteen; Sweden is one; Germany is not.

**FR-076 Nothing said of introduction** (Must; the failure path of FR-075)
If a species is not a vascular plant or Kew has no entry for it, then the page shall say nothing of
introduction.
Acceptance: Waxwing and Fir clubmoss have neither a diamond nor its key.

**FR-077 Lands counted apart** (Must)
WildFolio shall shade each land by its own count where GBIF counts it apart from the country that
governs it, though the outlines join them. A land GBIF counts with another is shaded with it:
Somaliland as Somalia, Northern Cyprus as Cyprus. The Siachen Glacier has no letters and stays
white.
Acceptance: a species recorded in France and not in French Guiana leaves French Guiana white.

**FR-078 Lands with no outline** (Must; the failure path of FR-077)
If a country with a record has no outline on the map, then it shall still stand in the list.
Acceptance: the robin's list holds Gibraltar.

#### Bookmarks

**FR-079 Keep a species** (Must)
When "Bookmark" is tapped on a species' page, WildFolio shall keep that species, save it and show the
button as "Kept", white on black; a tap on "Kept" lets it go.
Acceptance: a kept species is still kept after a restart.

**FR-080 Not saved** (Must; the failure path of FR-079)
If the bookmark cannot be saved, then WildFolio shall leave the button as it was and say so.
Acceptance: with a state file that cannot be written, "Bookmark" stays and the words are shown.

**FR-081 The list of bookmarks** (Must)
When "Bookmarks" is tapped on the front page, WildFolio shall list the kept species, last kept
first, each with its picture, sign, names and "Remove"; a tap on a row opens the species, whose Back
returns to the list. When none is kept the list shall say so and how to keep one.
Acceptance: keeping Waxwing then Hart's-tongue fern lists the fern first; removing both shows the
empty page.

**FR-082 A bookmark whose species is gone** (Must; the failure path of FR-081)
If a kept key is not in the guide, then WildFolio shall leave it out of the list, log it and keep the
others.
Acceptance: a state file with a key of no species lists the rest.

#### Any species

**FR-083 Any species** (Must)
When "Any species" is tapped, WildFolio shall open the page of a species chosen at random from the
whole guide, never the one opened that way last and none twice until every one has come. Back
returns to the front page.
Acceptance: with an order given from outside, 415 taps open 415 different species.

**FR-084 No chance to be had** (Must; the failure path of FR-083)
If no random number can be had, then WildFolio shall open the next species in the guide's order.
Acceptance: with a source that fails, two taps open two species.

#### Ferns, mosses and lichens

**FR-085 Three more groups** (Must)
WildFolio shall hold the groups Ferns (with horsetails and clubmosses), Mosses (with liverworts) and
Lichens, each with a sign, a list, habitats, a year, comparing, narrowing down and the journal as the
other groups have. The groups stand in one order everywhere: Birds, Mammals, Frogs and snakes,
Invertebrates, Flowers, Trees and shrubs, Ferns, Mosses, Fungi, Lichens, Seashore.
Acceptance: 30 ferns, 34 mosses and 26 lichens are listed; each opens.

**FR-086 First questions** (Must)
WildFolio shall ask first of a fern its frond (undivided, once divided, feathery, stems only), of a
moss how it grows (cushion or tuft, mat, flat lobes) and of a lichen its form (leafy, shrubby, crust,
cups).
Acceptance: "Feathery" with "Woodland" lists Soft shield fern among the possible matches.

**FR-087 A feature the source does not tell** (Must; the failure path of FR-086)
If a species' article does not tell the answer, then WildFolio shall say it is not recorded and shall
not leave the species out for it.
Acceptance: "Leafy" with "Yellow" lists Monk's-hood lichen with "Form not recorded".

**FR-088 Never eat** (Must)
The page and the narrowing down of a fern, a moss or a lichen shall carry the warning that fungi and
flowers carry. No word about eating, medicine or tea shall stand in their text.
Acceptance: the app's check for such words passes over all 90; each page has the warning.

**FR-089 The months of a fern** (Must)
WildFolio shall show the months the Plant Atlas gives for a fern's spores in a row named "Spores" and
never call them flowering.
Acceptance: Common polypody nowhere says "In flower".

**FR-090 A fern with no such months** (Must; the failure path of FR-089)
If the Plant Atlas gives a fern no spore months or no leaf months, then that row shall not be shown.
Acceptance: a horsetail with leaf months alone has the rows "Records" and "Leaf".

**FR-091 What the year is measured against** (Should)
Beneath the year of a fern, a moss or a lichen WildFolio shall say "Beside all ferns recorded in the
same month", with the name of the group.
Acceptance: inspection of the golden images.

**FR-092 A country alone** (Could)
When a country is tapped on a map, WildFolio shall name it with its number of records in place of
the number of countries and draw a thick line round its largest piece. A tap at sea finds a
country with records close by.
Acceptance: France names itself with its number; Brazil, with none, says "none"; the open sea
changes nothing.

#### Moving about and turning

**FR-040 Foot of the page** (Must)
WildFolio shall offer at the foot of the front page and every list: Home, Find,
Identify, Habitats and Journal.
Acceptance: each opens its screen from each of the others.

**FR-041 Corner menu** (Must)
WildFolio shall offer in the shared corner menu: About, Licence, Close WildFolio and
Back. About credits every source.
Acceptance: Close returns to the tablet's interface.

**FR-042 Layout follows the tablet** (Must)
When AppLoad reports a rotation, WildFolio shall draw whatever is showing again in
the landscape layout for codes 1 and 2 and in the portrait layout for codes 0 and 3,
keeping choices made, words entered and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the
new layout.

### 3.2 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-OFFLINE-001 | Every screen but an article not yet fetched works with the network off | Every screen test runs with a source that refuses |
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every screen; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-INK-001 | From a pen's movement reaching the application to asking AppLoad for its redraw takes at most 10 ms at the 95th percentile, with 2,000 strokes on the page | A timing run on the tablet |
| NFR-INK-003 | A tap on a tool draws the tools and its choices, never the page; it hands them to AppLoad: the tools within 100 ms, its choices within 300 ms | A timing run on the tablet; a test of what is drawn |
| NFR-INK-002 | The notebook opens in AppLoad's ultra fast refresh mode, chosen by hand from its five; every other screen uses the content mode | The shared `qtfb` test |
| NFR-START-001 | The front page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-MEMORY-001 | The application holds at most 150 MB of memory of its own after 50 species' pages; the built-in guide, which the system pages in and out, is counted apart | A reading on the tablet |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; pictures keep their own and ink may be ff00ff too | A test over the theme, as InkBoard's |
| NFR-COLOUR-002 | Text or a sign on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: groups have a sign and a name, bars a height | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | No text is smaller than 52 px except credits, picture credits, months' initials, notes beneath a year and the names beneath a notebook's tools and colours, never below 30 px | A test over the size table |
| NFR-PLACE-001 | No file in the application or the repository holds a place finer than a nation for any species | A test over the guide's fields; review of the packing command |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for, at CurioVault's pace and limits | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader or the journal | A test of the request; review of every request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is; a log line never holds a place, a note or the points of a stroke | The shared runtime's test; a test of the journal's messages |

Not claimed: that a species is or is not near the reader or lives in a country it is
recorded in, how many there are or that a
possible match is right. Records show where and when people looked. The guide holds a
small part of the species living in the United Kingdom and About says so.

### 3.3 External interfaces

On the tablet:

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

On the maintainer's computer, by the packing command:

- GBIF's species match and occurrence search; Kew's checklist through GBIF.
- The Plant Atlas file, checked by its SHA-256.
- Wikipedia and Wikimedia Commons.

### 3.4 Data requirements

- **List of species:** kept in the repository as text: GBIF's name and key, the
  peers, the common names, the group, the habitats, the Wikipedia article with its
  revision and the features, each with its sentence.
- **DATA-001 Counts:** the packing command shall count only records that are in the
  United Kingdom, from 2005 to 2025, of a species present and under CC0 or CC BY.
- **DATA-002 Features:** if a feature's sentence is not word for word in the article's
  named revision, then the packing command shall stop and name the species.
- **DATA-003 Pictures:** if a picture's licence is not CC0, public domain, CC BY or
  CC BY-SA or if its maker is not stated, then the packing command shall stop and name
  the species. Camera data, which may give a place, is taken out.
- **DATA-004 Names:** if GBIF does not match a name exactly as an accepted species,
  then the packing command shall stop and name it. Where GBIF knows two of a name, the
  list gives its author too.
- **DATA-005 Checked by eye:** each species' picture and sentences are looked at by a
  person before the species enters the list, since a sentence can be word for word
  and still be wrong.
- **DATA-006 Credits:** the packing command shall write in SOURCES.md, for each
  picture, its maker and links to its Wikimedia Commons file and to its licence. The
  file's name can say where the picture was taken, so it stays out of the app.
- **DATA-007 Records by country:** the packing command shall count records under CC0 or CC BY 4.0,
  from 2005 to 2025, present, neither fossil nor a living collection, with no known fault of position,
  by country alone. Records of an unknown country are left out.
- **DATA-008 Refused:** if a count cannot be had for a species, then the command shall name it and
  write no file.
- **DATA-009 Introduced:** the command shall mark a country only when every area of Kew's checklist
  within it that lists the plant says introduced. Doubtful entries are left out.
- **DATA-010 Country names:** each code shall have one name; if two outlines share a code, then the
  larger gives the name. Acceptance: AU is Australia.
- **DATA-011 Areas to countries:** the table from Kew's areas to countries shall be the app's own,
  since none with a licence was found.
- **Notebooks:** a file for each sighting beside the journal, holding its pages, layers
  and strokes, each stroke with its pen, its colour and its points, each point with its width.
- **State kept on the tablet:** the region, the bookmarks, the journal, its notebooks and articles read. They stay
  until the reader removes them; there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. The built-in guide carries its sources' licences:
Wikipedia's words are CC BY-SA 4.0; each picture has its own licence, shown with it;
the Plant Atlas and Kew's checklist are CC BY 4.0; the outlines of the countries are in the
public domain; GBIF's counts are drawn from records under CC0 and CC
BY, credited by the datasets that gave most. About and Licence say which is which;
NOTICE.md says what the GPL covers here.
Decision: words and pictures are built in, unlike in CurioVault and InkEpoch,
because a field guide is used where there is no network.

### 4.2 Localisation

English only. Common names are those used in the United Kingdom.

### 4.3 Risk

A personal reader; FMEA is disproportionate. Two risks shape the rules above:

- **A wrong name believed.** Someone eats or handles something on the strength of the
  guide. FR-022, FR-026 and the lack of any word about eating answer it.
- **A rare species disturbed.** NFR-PLACE-001 answers it: the guide knows no place finer than
  a nation.
- **A record taken for a home.** A stray, a garden plant or a mistake is counted like any
  other record. FR-073 answers it: the page says so and claims nothing more.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Ivory, forest green, brass and muted colours | White paper and pure colours | Muted shades read as grey on this panel (InkBoard NFR-COLOUR-002) |
| UK Species Inventory for names | GBIF's names | Counts are asked for by GBIF's key, so one source gives both |
| GBIF bulk downloads | GBIF's own monthly counts | One small request a species; no record is ever held |
| Raw counts by month | Shares of the peers' records | People record far more in some months: see 2.3 |
| Packs with checksums, signatures and rollback | The guide built into the app | One guide that comes with its app needs none of it |
| Maps of distribution | Countries shaded by their number of records | A count is free to use and says only what was recorded (FR-073) |
| iNaturalist, NBN Atlas and eBird | Not used | Not needed for these counts; many of their records may not be reused |
| Nature's Calendar for natural events | Plant Atlas 2020 for flowering and leaf | Its licence allows reuse |

## Appendix B: What proves the rules of the maps, the bookmarks and the three groups

The tests of the other rules name them in their comments.

| Rule | Test |
|---|---|
| FR-070 | `tests/fit` (`TestWhereOverTheGuide`), `internal/ui/paint` (`TestTheMapsAreShaded`) |
| FR-071 | `internal/ui/paint` (`TestTheButtonsOfASpecies`) |
| FR-072 | `internal/ui/theme` (`TestTheShadesOfTheMaps`), `internal/ui/paint` (`TestTheMapsAreShaded`) |
| FR-073 | `tests/fit` (`TestThePagesOfWhereClaimNothing`) |
| FR-074 | `internal/ui/paint` (`TestTheListOfCountriesTurns`), `tests/fit` (`TestEveryPageOfWhereFits`) |
| FR-075, FR-076 | `tests/fit` (`TestWhereOverTheGuide`), `internal/infrastructure/guide` (`TestWhereTheSpeciesAre`) |
| FR-077, FR-078 | `tests/fit` (`TestLandsCountedApart`); the shared module's `infrastructure/countries` |
| FR-079 | `internal/application` (`TestKeepingABookmark`) |
| FR-080 | `internal/application` (`TestABookmarkThatCannotBeSaved`), `internal/ui/app` (`TestBookmarks`) |
| FR-081 | `internal/ui/app` (`TestBookmarks`), `internal/ui/paint` (`TestThePageOfBookmarks`) |
| FR-082 | `internal/application` (`TestTheBookmarksOfAnotherGuide`) |
| FR-083 | `tests/fit` (`TestAnySpeciesOpensThemAll`), `internal/domain` (`TestASpeciesByChance`), `internal/ui/app` (`TestAnySpecies`) |
| FR-084 | `internal/application` (`TestAnySpecies`) |
| FR-085 to FR-087 | `tests/fit` (`TestTheThreeGroups`) |
| FR-088 | `tests/fit` (`TestTheThreeGroups`), `internal/infrastructure/guide` (`TestEverySpeciesIsWhole`) |
| FR-089, FR-090 | `tests/fit` (`TestTheThreeGroups`), `internal/ui/paint` (`TestTheRowsOfAPlantsYear`) |
| FR-091 | `internal/application` (`TestWhatAYearIsBeside`) |
| FR-092 | `internal/application` (`TestACountryTapped`), `internal/ui/paint` (`TestACountryPickedIsMarked`) |
| DATA-007, DATA-008 | `internal/infrastructure/sources` (`TestTheRecordsOfEachCountry`, `TestWhereASpeciesIs`) |
| DATA-009 | `internal/infrastructure/sources` (`TestWhereAPlantIsIntroduced`) |
| DATA-010, DATA-011 | `internal/infrastructure/sources` (`TestTheListOfCountries`) |
