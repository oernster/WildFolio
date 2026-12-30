# WildFolio

![The front page for December in landscape: one species leading, six more with why each is shown, the eleven groups and Any species above them](cmd/screenshot/testdata/wildfolio-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/wildfolio-front-portrait.png).
A tap opens [a species](cmd/screenshot/testdata/wildfolio-species-landscape.png);
[Identify](cmd/screenshot/testdata/wildfolio-identify-landscape.png) helps put a name
to one and [Where](cmd/screenshot/testdata/wildfolio-where-landscape.png) maps the countries it is
recorded in. Each sighting has [pages to write on](cmd/screenshot/testdata/wildfolio-notebook-portrait.png).*

A field guide to the wildlife of the United Kingdom for the reMarkable Paper Pro.
It shows which species people record in each month, helps you put a name to what
you saw and keeps a private journal of it. The guide is built in, so that part
needs no network. A full Wikipedia article needs Wi-Fi the first time you open it.

> **Commercial licences available.** WildFolio is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the records, the words and the
> pictures keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes to know what is about at this time of year.

## Who it is not for

- An unmodified tablet.
- Anyone outside the United Kingdom: its species and its months are those of the United
  Kingdom. Of other countries it knows only how many records each has.
- Anyone who needs a name to be certain. It offers possible matches from a small
  part of the species living here.
- Anyone looking for food. Never eat a wild plant or fungus on the strength of
  this guide.

## What it does

- **This month:** seven species worth looking for in landscape and eight in portrait, each
  with why it is shown.
  Step to any month or choose England, Scotland, Wales or Northern Ireland.
- **A species:** its picture, what to look for, its habitats and its year
  month by month. **Read more** opens its Wikipedia article; that needs Wi-Fi the
  first time and is then kept on the tablet.
- **Where** maps the countries a species is recorded in, the world and Europe closer, with
  the number of records in each. Tap a country to name it. A plant that Kew's
  checklist calls introduced somewhere is marked there.
- **Bookmarks** keep the species you want to come back to.
- **Any species** opens one by chance, none twice until every one has come.
- **Find** lists species by the first letters of any word in their names.
- **Habitats** lists what lives in woodland, by the coast and in six more places.
- **Identify** asks what you saw, then lists what agrees and why. Two or three can
  be compared side by side.
- **Journal** keeps what you saw, when and how many, with a place and a note of
  your own if you want them. Write the number and the place
  [with the pen](cmd/screenshot/testdata/wildfolio-sighting-portrait.png) or type them.
  It can be saved as a CSV file.
- **Write with the pen** on pages of their own for each sighting: nine pens in ten
  colours, erasers, undo, up to five layers and four kinds of paper. Circle ink to
  move, resize, turn, copy or cut it; hold the pen still to straighten a line or shape.
  What you write is saved as you go.
- **Turns with the tablet** between a landscape and a portrait layout.

## What it does not claim

- The bars of a year show when people record a species, not how many there are. The maps
  show where, which is where people look: some records are strays or mistakes.
- It holds 415 species across eleven groups: birds, mammals, reptiles and
  amphibians, invertebrates, flowers, trees and shrubs, ferns, mosses, fungi, lichens
  and the seashore.
- It never says where in a country a record was made: its counts go no finer than a
  nation. A few of Wikipedia's sentences name a county or a moor and some of the picture
  files that SOURCES.md links to have a place in their names.
- It does not turn handwriting into typed text. Your pages are not in the CSV file; a
  number or a place written by hand says "written by hand" there.
- It has no camera, no account and no active AI in the software. Your journal never leaves the tablet.
  The only requests it makes are for an article you ask to read. Each names the
  app, its version and this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| When and where species are recorded | counts of records by month and by country from [GBIF](https://www.gbif.org) |
| Introduced plants | the World Checklist of Vascular Plants, Royal Botanic Gardens, Kew |
| Maps | [Natural Earth](https://www.naturalearthdata.com), through reMarkablePro-common |
| Flowering, spores and leaf | [Plant Atlas 2020](https://zenodo.org/records/11092846) |
| Words and pictures | Wikipedia and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

[SOURCES.md](SOURCES.md) names every article, picture and licence.

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/WildFolio/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick WildFolio and press Install.
4. Open AppLoad on the tablet and start WildFolio.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/WildFolio.git
Set-Location WildFolio
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/WildFolio.git
cd WildFolio
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source and adding a species
- [SOURCES.md](SOURCES.md): what the guide is made of and who by

## Room on the tablet

WildFolio takes about 64 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

WildFolio is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="docs/donate-large.png" alt="Donate to WildFolio" width="120"></a>

## Licence

GPL-3.0; see [LICENSE](LICENSE). A commercial licence for my own code is also
available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The guide built in keeps its sources' licences:

- Wikipedia's words, here in `species` and in the guide, are
  [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
- Each picture has its own licence, shown beside it in the app and listed in
  [SOURCES.md](SOURCES.md).
- The Plant Atlas and Kew's checklist are [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- The counts come from records published through GBIF under CC0 or CC BY 4.0.

[NOTICE.md](NOTICE.md) says what the GPL covers and what it does not.
