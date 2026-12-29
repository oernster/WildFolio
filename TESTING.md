# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is
checked first and stops it; the rest run at the same time, each told in this
order. Any failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or where a
   statement was run by no test; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain` | 100% | reachable with no network, no device and no clock |
| `internal/application` | 100% | the same, through hand-written stores |
| `internal/infrastructure` | none | the lines left are failures of the disk or of a guide built into the binary |
| `internal/ui` | none | the loop and the layout are measured above 95%; the drawing is proved by the golden images and by `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain`: runs of months round the year's end; which months are peaks; a
month borrowed from the whole kingdom; the highlights and the front page for each
day; finding by letters whatever the accents; what agrees with an answer and what
is not known; the species most alike; a species by chance, none twice until all have
come; what a sighting may hold.

`internal/application`: every way the desk changes, its words and what it saves; why
a species is shown and why it matches; a bookmark kept, let go, not saved or of a species
no longer there; where a species is recorded and what a tap on a country says; a sighting that cannot be saved is said to
be; a species no longer in the guide keeps its name; places are left out of the
copy unless asked for. A notebook goes with its sighting. What the pen does in one is
tested in the shared module, as are dates, the order and the numbers of the journal, its
copy and the files of the notebooks.

`internal/infrastructure/guide` reads the guide built in. It is the one the lists in
`species` make, every species is whole with a picture and its credits, December's
highlights are those REQUIREMENTS.md names, no fern has flowers, the countries a snowdrop
was introduced in are those Kew's checklist gives and no count is of a place finer than a
nation. SOURCES.md credits
exactly what is there.

`internal/infrastructure/sources` makes a guide from stand-ins for GBIF, Kew's checklist,
Wikipedia and the Plant Atlas. Each thing that must stop the guide is planted: a name matched
loosely, a sentence that changed, a picture with no maker or a closed licence, a
word about eating, a country or an area with no name, another file in place of the Plant
Atlas.

`internal/infrastructure/journal`: the journal reads back as written, ink included; one
kept before there was ink reads as it did; a damaged one is set aside.

`internal/ui/layout`: nothing overlaps on any screen in either layout, every key
answers in its middle, no text is under its size.

`internal/ui/paint`: pictures keep their shape, a page without its picture still
draws, words that do not fit are told and every message fits. Countries are shaded by their
records, a country picked has a thick line and an arrow is drawn only where it leads. A sighting's box drawn part
by part is the one drawn whole; in the journal, writing of any size stays in its row, clear
of the words.

`internal/ui/app` runs the real loop on a fake screen that taps, turns and closes,
finding each place to tap as the painter answers it: every control, going back, a
turn on each screen, an article fetched, kept, late or refused, faults beside the
loop and in drawing. Its pen writes in a notebook; ink is saved on leaving and as the
window closes. In a sighting's boxes it writes over what was typed and rubs out; beside
them it taps. The screen is left to settle while the rubber moves. It counts the
requests: none before an article is asked for.

`tests/fit` lays out every page of the real guide: each species, month, list and
comparison and the answers to each question, for all five regions in both layouts; then
every page of where each species is recorded, every country named and the bookmarks with the
whole guide kept.
No word may be cut and no two places to tap may overlap.

`cmd/screenshot` compares 85 screens over the real guide with their golden images.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock.

`cmd/packguide` does reach the network. It is run by hand when the list changes
([DEVELOPMENT.md](DEVELOPMENT.md)) and is not part of the gate. Whether a sentence is
true and a picture clear is judged by a person before a species enters the list.
How the colours, the text and the photographs read on the panel is checked by hand
on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept. The README shows
some of them:

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the screens on the tablet

`tests/speed` times ten screens in each layout from the desk to the frame handed to
AppLoad, every picture read afresh, then the loading of the guide with its maps and a pen on a page
of 2,000 strokes. It holds no checks, so read the times against the 2 seconds of
NFR-SPEED-001 and the 10 ms of NFR-INK-001. Close every other
app first:

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

The pen needs more turns than two: run it alone with `-test.bench=Ink -test.benchtime=500x`.

## Running part of the suite

```powershell
go test ./internal/domain/
```

```powershell
go test -run TestIdentifying ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
