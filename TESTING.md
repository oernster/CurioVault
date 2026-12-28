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

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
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
| `internal/application` | 100% | the same, through hand-written fakes of its ports |
| `internal/infrastructure` | none | measured at 92% and 100%; the lines left are failures a healthy disk and a well-formed page do not give |
| `internal/ui` | none | measured above 95%; the lines left in the run loop are races the fake screen cannot time |

## What each suite proves

`internal/domain`: an edition takes the categories in turn; no topic returns
until its category has shown them all; a refused topic stays unseen; a changed
topic list keeps what was seen; an edition falls due on a later date only.

`internal/application`: an edition's words are kept before it counts; a kept
article is not fetched twice; a refusal, three failures in a row and a full
disk each end the attempt with the reason; the state and the choice of
categories survive a restart; what cannot be saved is said; every screen's
words, credits included.

`internal/infrastructure/memory` and `topics`: the state and the settings read
back as written, at least 80 topics a category with none twice and no
picture named for two. The pace of
requests, the reading of Wikipedia's pages and the kept articles are the shared
module's, tested there.

`internal/ui/layout`: one to eight category tiles fill their block in both
layouts and never overlap; the lead's words stay in their box.

`internal/ui/paint` compares 22 frames with their golden images, in both
layouts: the front page whole, without two of its pictures and with its
pictures on their way; lists; an article; the shared screens. It also measures
every label in the real fonts against its place.

`internal/ui/app` runs the real loop on a fake screen that taps, turns and
closes: each day's edition, reading left alone at midnight, the network gone at
each point, the tablet held awake for as long as something is fetched, an edition
fetched to the end behind the menu, every way into an article and back, turning,
pictures that fail, Random given up on, faults beside the loop and in drawing, the ways a run ends.

`internal/ui/shot`: the README's pictures are the right sizes with their
credits; titles that do not fill an edition are refused.

The root's own test holds the name the app gives the sites it reads: its name,
version and public page.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. They hold no copied
article or picture: words are samples and pictures are generated.

`cmd/checktopics` does reach Wikipedia. It is run by hand after a topic list
changes ([DEVELOPMENT.md](DEVELOPMENT.md)) and is not part of the gate. How the
colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `internal/ui/paint/testdata` is looked at before it is kept:

```powershell
go test ./internal/ui/paint/ -update
```

## Running part of the suite

```powershell
go test ./internal/domain/
```

```powershell
go test -run TestReadingIsNotInterrupted ./internal/ui/app/
```

The run loop's tests also pass under the race detector, which needs a C
compiler:

```powershell
go test -race ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
