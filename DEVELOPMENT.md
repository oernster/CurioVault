# Development

How to work on CurioVault from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address> [settings file]` and `common.sh --check`.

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
git clone https://github.com/oernster/CurioVault.git
```

```powershell
Set-Location CurioVault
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
3. Empties `build\curiovault`.
4. Builds `cmd/curiovault` for `linux/arm64` with no C code into
   `build\curiovault\curiovault`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close CurioVault first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/curiovault/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\curiovault\curiovault).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/curiovault/curiovault"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| Articles and pictures | `/home/root/.cache/curiovault/` |
| The log | `/home/root/.cache/curiovault/curiovault.log` |
| Editions, bookmarks and history | `/home/root/.config/curiovault/state.json` |
| The categories turned off | `/home/root/.config/curiovault/settings.json` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/curiovault/curiovault.log"
```

Dates follow the tablet's own time zone, which is UTC unless it is set;
[Inkquirer's notes](https://github.com/oernster/Inkquirer/blob/main/DEVELOPMENT.md#the-time-zone)
say how to set it so that it lasts.

## The topic lists

`internal/infrastructure/topics` holds one text file for each category, a
Wikipedia title on each line. `Title | File name.jpg` names a picture on
Wikimedia Commons to use in place of the article's own. After changing a list,
check it:

```powershell
go run ./cmd/checktopics -category astronomy
```

It names each topic with no article of that title, no opening, no short
description or no picture that can be shown. The exit code is 1 when it names
any. It asks at half the app's own pace.

## The dated sentences

`internal/infrastructure/known` holds what On this day and the timeline show:
each line has a sentence, its article, the revision it was read from, the
Wikidata item and property that state the same date, then the date. After
changing one, check that the sentence stands in that revision:

```powershell
go run ./cmd/checkdates
```

It names each sentence that does not. Every answer is kept in `build/sources`, so
a second run asks only for what is new; the first takes about half an hour at
the pace it keeps. The Wikidata date is not asked for again: hold a new line
against its item by hand.

## The README pictures

```powershell
go run ./cmd/screenshot -out docs -day 2026-12-22 -moment "Orion Nebula" -titles "Astrolabe|Orion Nebula|Mask of Tutankhamun|Giant's Causeway|Diatom|Printing press|Magna Carta|Lockheed SR-71 Blackbird"
```

It fetches the eight topics named and the moment's article, then draws both
front pages, the lead article and four more pages in both layouts: Find, On this
day, the timeline and the moment. It prints the credits of the pictures shown:
they go in the README's table. `-keep <folder>` keeps what was fetched for the next run.

## Removing it

These delete the app, then everything it kept, bookmarks included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/curiovault"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/curiovault /home/root/.cache/curiovault"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "CurioVault needs Wi-Fi" | the first edition could not be fetched | turn Wi-Fi on, then choose New edition in the menu |
| "No new edition could be fetched." | the next edition was not kept in time and the network or Wikipedia did not answer | nothing: it tries again every 30 minutes; the log says why |
| "Not searched: Wikipedia could not be reached." | the network or Wikipedia did not answer | tap Try again |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close CurioVault, deploy again |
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
- The five images in `assets/` are originals and are never changed.
- A golden image is redrawn only for a deliberate change, then looked at.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
