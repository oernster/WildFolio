# Development

How to work on WildFolio from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/WildFolio.git
```

```powershell
Set-Location WildFolio
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\wildfolio`.
4. Builds `cmd/wildfolio` for `linux/arm64` with no C code into
   `build\wildfolio\wildfolio`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close WildFolio first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/wildfolio/` and
never touches the journal or anything else the app keeps. To be sure the tablet runs
what you built, compare the two hashes:

```powershell
(Get-FileHash build\wildfolio\wildfolio).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/wildfolio/wildfolio"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| The journal | `/home/root/.config/wildfolio/journal.json` |
| The handwritten pages, a file a sighting | `/home/root/.config/wildfolio/notebooks/` |
| The region and the pens last chosen, the bookmarks | `/home/root/.config/wildfolio/state.json` |
| The journal's copy, when asked for | `/home/root/wildfolio-journal.csv` |
| Articles and their pictures | `/home/root/.cache/wildfolio/` |
| The log | `/home/root/.cache/wildfolio/wildfolio.log` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/wildfolio/wildfolio.log"
```

To back up the journal with its handwritten pages:

```powershell
scp -r root@<tablet address>:/home/root/.config/wildfolio .
```

The app's screens can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## Adding a species

The species are text in `species`, one file a group. Each file says at its top what
its lines mean.

1. Print its article's sentences with the revision, the picture and the
   picture's credits:

   ```powershell
   go run ./cmd/packguide -article "Common frog"
   ```

2. Look at the picture. An article's picture can show another sex, a young one or
   something else again. `picture:` names a better one from the article.
3. Write the species into its group's file. Copy each sentence whole; choose
   only those that are true and clear. In brackets go the answers it gives to the
   group's questions. For flowers, trees, ferns, mosses, fungi and lichens, no sentence about eating
   or medicine.
   `author:` is needed only where GBIF knows two of a scientific name.
4. Make the guide:

   ```powershell
   go run ./cmd/packguide
   ```

   It names whatever is wrong. When all is well it writes the guide,
   `species\pictures.json` (each picture's file name) and `SOURCES.md`; it keeps the sources' answers in `build\sources`, so a second
   run asks only for what is new. Delete that folder to count everything afresh.
5. Run `.\test.ps1`. `tests/fit` says whether every word has room in both
   layouts. A golden image that changes is looked at, then redrawn.

GBIF and Wikipedia are asked one thing at a time with a pause between. The Plant
Atlas's address and SHA-256 are in `internal/infrastructure/sources/plants.go`.
`species\countries.txt` names the countries and says which areas of Kew's checklist lie
in each: a country GBIF counts by that is not there stops the guide.

## Removing it

The first deletes the app. The second deletes what it kept, **the journal
and its handwritten pages included**. Neither can be undone. The journal's copy,
`/home/root/wildfolio-journal.csv`, stays until you delete it.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/wildfolio"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/wildfolio /home/root/.cache/wildfolio"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Needs Wi-Fi the first time" | the article is not kept yet and could not be fetched | turn Wi-Fi on, tap "Read more" again; the log says why |
| "Wikipedia is busy; try again later" | Wikipedia asked the app to wait | try again later; the guide is not affected |
| "Not saved: it could not be written." | the journal's file could not be written | the log says why; what you entered stays on the screen |
| "The old journal is unreadable; it is kept." | `journal.json` is damaged | the old file is beside it, its name ending in `.unread` |
| "The old pages are unreadable; they are kept." | a notebook's file is damaged | the old file is in `notebooks`, its name ending in `.unread` |
| "Not saved yet. Done twice leaves it unsaved." | a notebook's file could not be written | the log says why; it is tried again at each change |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close WildFolio, deploy again |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About, the log and
the name the app gives when it fetches; the build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- Nothing about eating and no place of a record finer than a nation, in the app or here.
- "In flower" comes only from the Plant Atlas. Records say "most recorded".
- A match is "possible", never certain.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
