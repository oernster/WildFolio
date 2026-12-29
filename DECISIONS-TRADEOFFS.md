# Decisions and trade-offs

The deliberate choices behind WildFolio: what was chosen, over what, what it gains and what it costs. The
detail is in [ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is recorded once, in
reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md);
this document holds only what is WildFolio's own.

## What it is

**A field guide to one country.** Its species, its months and its common names are those of the United
Kingdom, so a page can say what is about this month. Anywhere else it is of little use.

**A few hundred species, each looked at by a person.** Every picture and every sentence was read before it
went in, since a sentence can be copied correctly and still be wrong. That is a small part of what lives
in the country and the app says so.

**The whole guide is in the app.** A field guide is used where there is no network, so words and pictures
come with it rather than as packs to download. The app is large for it and a new species means a new
version.

**Nothing about eating.** Every page and every list of possible matches for plants, fungi and lichens says
never to eat one on the strength of the guide; no sentence there speaks of eating or medicine. Foragers
are turned away and some true sentences are left out.

**No conservation status.** It differs by authority, by place and by year. The guide does not say that a
species is threatened, even where it is well known to be.

## The seasons

**Months from what people record.** Counts of records show when a species is seen, for every group alike
and with no expert's judgement in between. They show when people look and what they notice, not how many
there are, which the page has to say.

**A share of like species rather than a raw count.** People record far more in some months than in others,
so a bird is measured against all birds of the same month. Raw counts would make every insect a summer
one. The result is a figure with no unit, shown as three heights of bar and not as a number.

**A thin month is borrowed or left as a question mark.** Where a nation has too few records in a month,
the figure for the whole United Kingdom stands in and the page says so. Where that is thin too there is no
figure. Differences between the nations are lost in just those months.

**"In flower" from the Plant Atlas alone.** Records say only "most recorded", since a plant is recorded
out of flower too. No animal's page says from its records that it is breeding or migrating, even where the
pattern is plain.

**A fern's months are of its spores.** The Plant Atlas has one column for flowers and spores; the guide
never calls a fern's flowering. Those months do not bring a fern to the front page either.

**One of every group before a second of any.** One group could otherwise fill the front page. A stronger
candidate can wait behind a weaker one from another group.

## Putting a name to it

**Possible matches, never a name.** There is no percentage and no camera; each match says what it agrees
with. The reader has to make the last step alone.

**A gap never rules a species out.** If its article does not tell a colour, then the species stays in the
list, lower down, with "not recorded" beside it. Lists stay longer than they would if silence counted as
no.

**Three questions for each group.** One of its own, then colours and habitat. That is soon answered but
cannot part two species that differ only in a detail.

**Sentences chosen by a person, checked by a machine.** The answers come from sentences picked out of an
article by hand, each held to one revision of it. A program reading the articles by itself would have
taken in garbled ones. Each species takes time to add.

**Pictures are shown whole.** A crop can cut off the very feature to look for. Tall and wide pictures
leave empty space beside them.

## Where it is recorded

**Countries shaded by their records, not a map of where a species lives.** Counts are free to use and say
only what was recorded. A drawn range would be a claim that no free source makes for all of them. The map
shows strays, mistakes and where people look along with the rest.

**Never "lives here", "native" or "absent".** The page says that a species is recorded in a country and
how often. A reader who wants to know whether it belongs there has to look elsewhere.

**No record's place finer than a nation.** The guide asks only for counts, so a rare species cannot be
found through them. It cannot say what has been seen near the reader either. A few of the quoted sentences
do name a county or a moor.

**Introduced only where Kew's checklist says so throughout.** A plant is marked in a country when every
area there that lists it calls it introduced. One brought from one end of a country to the other is
therefore not marked and which area belongs to which country is the project's own table.

**Lands that are counted apart are shaded apart.** French Guiana is not coloured because France is. The
outlines join such lands and have to be parted again for it; a few disputed or tiny lands still have no
colour of their own.

## Where it comes from

**One source for names and counts.** GBIF gives both under one number, so a name can never be matched to
the wrong count. The names are GBIF's, whatever a British checklist calls a species.

**Counts, never the records themselves.** One small question a species is enough and nobody's sighting is
held. The guide cannot be counted again in another way without asking afresh.

**Only records that anyone may use.** Those under narrower licences are not counted, which leaves out
many. The few collections that gave most weigh most in what remains.

**Other wildlife services are not asked directly.** iNaturalist, the NBN Atlas and eBird were not needed
for these counts and many of their records may not be reused. What reaches GBIF under an open licence is
counted there.

## The journal

**A sighting is a form with a notebook.** The species, the date and whether the reader is sure can be
listed and counted; everything else can be written with the pen on pages of its own. Two places hold what
was seen and only the form goes into the copy.

**The number and the place are written or typed, whichever came last.** A box holds one or the other and
never both. A handwritten number cannot be added up and reads "written by hand" in the copy.

**A sighting needs no name.** What was seen can be kept before it is known, as "Not named". Such entries
do not count among the species seen.

**The copy leaves places out unless asked.** A table that is passed on gives away no place by accident. A
reader who wants them has to choose so each time.

**A sighting keeps the names it was saved with.** It can be read even if a later guide no longer holds the
species. A name corrected in the guide is not corrected in the journal.

## Finding the way

**The month opens the app, not a list of groups.** What is worth looking for now comes first and another
species leads each day. A reader who knows what they want goes through Find instead.

**A species by chance, none twice until all have come.** It shows corners of the guide that nobody would
look up. The order is forgotten when the app closes, so a species can come again after that.

**Bookmarks hold a species by its number.** They stay right when the guide grows or is put in another
order. One whose species is gone is left out of the list without a word to the reader.
