# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md); the approved front
page in [LAYOUT-MOCKUP.svg](LAYOUT-MOCKUP.svg) (landscape) and
[PORTRAIT-MOCKUP.svg](PORTRAIT-MOCKUP.svg) (portrait).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock; the shuffle and the time are handed to it | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Requests to one host start at least five seconds apart; a host that refuses is left alone | `internal/infrastructure/pace/pace_test.go` |
| I-7 | An edition is shown only once its words are all kept | `internal/application/stock_test.go` (`TestAnEditionIsFetchedAndKept`) |
| I-8 | The edition never changes under an article, a list or the menu | `internal/ui/app/app_test.go` (`TestReadingIsNotInterrupted`) |
| I-9 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | `internal/ui/app/faults_test.go` |
| I-10 | Every screen draws exactly as its golden image; no worded label is wider than its place | `internal/ui/paint/paint_test.go` |

## 2. Layers

```
internal/domain             the rules: Article and its Pictures; Deck (a category's
                            topics in this tablet's order, those seen), Draft (an
                            edition being filled, the categories in turn), Edition,
                            Prepared; Drawable and WithoutAside (what is left out of
                            the words); history and bookmarks
internal/application        what the app does: Stock (fetch an edition, its articles'
                            pictures, a random article), Cabinet (what the tablet
                            remembers, saved at every change), Composer (the front
                            page, a list and an article, worded); the ports
internal/infrastructure/
  pace                      an HTTP transport that parts requests to one host, waits
                            out a short refusal, leaves a longer one alone
  wikipedia                 Source: an article from one request for its words and one
                            for its pictures; the page's HTML read into parts,
                            equations from their MathML; Survey checks a topic list
  topics                    the hand-picked lists, one text file a category
  library                   the kept articles, a file each, with an index
  memory                    the state file and the settings file
internal/ui/
  theme                     the categories' colours
  layout                    where everything sits in each layout; the type sizes
  paint                     the front page, a list, an article and the signs; the
                            menu, toggles, About and Licence are the shared screens'
  app                       the run loop
  shot                      the README's pictures
cmd/curiovault              the composition root
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the README's pictures
cmd/checktopics             checks the topic lists against Wikipedia
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
tests/structural            the shared guards over this tree
```

## 3. How it runs

### 3.1 An edition

`Draft.Propose` takes the categories chosen in turn and offers each one's next
unseen topic. `Stock.Edition` fetches its words, keeps them and takes the
topic; one that cannot be fetched is refused, stays unseen and gives way to the
next. Three failures in a row, a refusal by the host or a full disk end the
attempt. With eight topics kept, the front page's four pictures are fetched.

`Cabinet.Prepare` keeps the result as the next edition. `Cabinet.Advance` shows
it with today's date; only then do its topics count as seen. An edition
prepared before the categories were changed no longer counts.

### 3.2 The loop

One goroutine, `app.Run`, owns the state and the screen. The front page is at
the bottom of a stack of places; an article or a list opens over it, each
keeping its page, so Back shows what was there. Everything slow runs beside the
loop and answers through a channel with the number of the run it belongs to;
the answer of a run since stopped is ignored.

- **Fetching:** one job. In the ordinary case it fetches the pictures inside
  the present edition's articles, then the next edition, then the pictures
  inside its articles. When the next edition is waited for, it comes first. A
  failure is tried again after 30 minutes.
- **Pictures:** the front page's four are read together and drawn in one go;
  the reader reads the page showing, then the page after it. Pictures no longer
  shown are let go. One that could not be had is tried again on coming back.
- **Staying awake:** the tablet sleeps within seconds of the last touch, which
  stops every program on it. Each of these three holds it awake until it ends
  (the shared `awake`). The date and a waiting retry are looked at every five
  seconds against the clock, since a timer stands still during sleep.
- **Random:** any other tap that is answered gives the search up. A line says
  an article is being fetched only when it takes over half a second.

### 3.3 An article's words

The page's HTML is walked once. Reference marks, tables, information boxes and
the closing sections are left out (FR-024). Raised and lowered letters become
Unicode ones where the font has them. An equation is written on one line from
its MathML, else "[equation]" stands in for it and the log names the article.
Letters the fonts lack are left out as the screen is worded, so the kept
article stays whole.

### 3.4 What is kept

| File | Holds |
|---|---|
| `~/.cache/curiovault/articles/` | one file an article, named by the SHA-256 of its title; `index.json` for the lists |
| `~/.cache/curiovault/pictures/` | each picture as fetched, named by the SHA-256 of its address |
| `~/.config/curiovault/state.json` | the present and the next edition, the decks, history and bookmarks |
| `~/.config/curiovault/settings.json` | `categoriesOff` |

Every file is written whole or not at all (the shared `atomic.Write`). A state
file that cannot be read is moved aside rather than written over. Nothing is
ever removed to save space.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/choice` | the categories on and off, the last one staying |
| `application/story` | the `Pictures` port and an article's view |
| `infrastructure/webjson`, `markup`, `picture`, `kept`, `atomic`, `jsonkey` | JSON answers, HTML, pictures within limits, kept pictures, whole writes, the settings key |
| `infrastructure/qtfb`, `runtime`, `awake`, `genicon` | the screen, the log, staying awake while fetching, the launcher icon |
| `ui/canvas`, `ui/theme` | drawing, the pure hues and the black or white that reads on each |
| `ui/screens` | the menu, toggles, About, Licence, messages and the paged story that an article is |
| `testkit`, `archtest` | golden images, the fake screen, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Topics | lists picked by hand | Wikipedia's own random article or categories | those bring stubs and lists; every topic here was checked for an article, an opening, a short description and a picture |
| Pace | five seconds between requests, a named wait of up to a minute waited out | two seconds | at two the ninth request was refused; at five a whole edition took 93 seconds with one short wait |
| When the next edition is fetched | as soon as one is shown | when its day comes | a new day then needs no network (FR-015) |
| Order of fetching | the present articles' pictures first | the next edition first | what is on screen is what is read next |
| Words kept | the article whole, letters the fonts lack included | the words as drawn | a later font can show more |
| Laying an article out | once for each layout, kept while it is open | at every page | the longest article measured ran to 67 pages; laying one out took up to 0.3 seconds on the tablet, drawing a page up to 0.5 |
| Storage | everything kept | a limit | the tablet has tens of gigabytes free; an article is small |
| Pictures from NASA and museums | through Wikimedia Commons | their own services | Commons states each picture's author and licence in one form |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
