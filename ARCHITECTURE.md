# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md); the approved front
page in [LAYOUT-MOCKUP.svg](LAYOUT-MOCKUP.svg) (landscape) and
[PORTRAIT-MOCKUP.svg](PORTRAIT-MOCKUP.svg) (portrait). Every other page has a
`LAYOUT-…-MOCKUP.svg` and a `PORTRAIT-…-MOCKUP.svg` beside them. One thing was
settled after the drawing: in landscape the lead's picture is shown whole.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock; the shuffle and the time are handed to it | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Requests to one host start at least five seconds apart; a host that refuses is left alone | the shared module's `infrastructure/pace/pace_test.go` |
| I-7 | An edition is shown only once its words are all kept | `internal/application/stock_test.go` (`TestAnEditionIsFetchedAndKept`) |
| I-8 | The edition never changes under an article, a list or the menu | `internal/ui/app/app_test.go` (`TestReadingIsNotInterrupted`) |
| I-9 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | `internal/ui/app/faults_test.go` |
| I-10 | Every screen draws exactly as its golden image; no worded label is wider than its place | `internal/ui/paint/paint_test.go`, `pages_test.go` |
| I-11 | Every page of what is built in shows its words whole, in both layouts; no two places for a tap overlap | `tests/fit/fit_test.go` |
| I-12 | A date is shown only as finely as its sentence states it; every day of the year has an event | `internal/infrastructure/known/known_test.go` |
| I-13 | An article found by a search joins no edition, no category's list and not Random | `internal/application/find_test.go` (`TestAnArticleIsHadByItsTitle`) |

## 2. Layers

```
internal/domain             the rules: Deck (a category's topics in this tablet's
                            order, those seen), Draft (an edition being filled, the
                            categories in turn), Edition, Prepared; history and
                            bookmarks; Subjects (found by their letters), Event,
                            Moment and Date (as fine as it is known), Day
internal/application        what the app does: Stock (fetch an edition, a random
                            article, over the shared reading.Stock), Cabinet (what the tablet
                            remembers, saved at every change), Composer (the front
                            page, a list, an article, a day, the timeline and what
                            is found, worded), Search (its answers so far); the ports
internal/infrastructure/
  topics                    the hand-picked lists, one text file a category
  memory                    the state file and the settings file
  known                     what is built in beside the lists: events, moments and
                            short descriptions
  search                    Wikipedia's own search
internal/ui/
  theme                     the categories' colours
  layout                    where everything sits in each layout; the type sizes
  paint                     the front page, a list, an article and the signs; Find,
                            a day and the timeline, each carrying its places for a
                            tap; the menu, toggles, About and Licence are the shared
                            screens'
  app                       the run loop
  shot                      the README's pictures
cmd/curiovault              the composition root
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the README's pictures
cmd/checktopics             checks the topic lists against Wikipedia
cmd/checkdates              holds every dated sentence to its article's revision
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
tests/structural            the shared guards over this tree
tests/fit                   every page of what is built in, drawn and measured
tests/speed                 timings for the tablet; no checks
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
loop and answers through a channel; the answer of a run since stopped is
ignored. An edition's fetch has a channel of its own with room for every answer,
so it goes on to the end while the menu or another shared screen is open.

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
- **Errands:** what the reader waits for (Random, a search, an article not kept
  yet) runs one at a time. Any other tap that is answered gives it up. A line
  says what is being fetched only when it takes over half a second. An article
  opened this way has its pictures kept beside the loop.

### 3.3 An article's words

The shared `wikipedia` package reads them. The page's HTML is walked once. Reference marks, tables, information boxes and
the closing sections are left out (FR-024). Raised and lowered letters become
Unicode ones where the font has them. An equation is written on one line from
its MathML, else "[equation]" stands in for it and the log names the article.
Letters the fonts lack are left out as the screen is worded, so the kept
article stays whole.

### 3.4 Finding, days and the timeline

These pages draw what is built in, so they need no network. Each is drawn as a
frame with its own places for a tap (`paint.Drawn`), so what is seen and what
answers cannot differ.

Letters tapped are held against the start of every word of every title, accents
aside, with found articles among them. Search Wikipedia asks for 50 at a time
and for more only when a page needs it. A title that is a subject opens as that
subject, with its category. Any other is kept with none, which is what keeps it
out of editions, lists and Random.

A sentence, its article's revision, its Wikidata item and its date were joined
when the data was made. A test holds each date against its own sentence;
`cmd/checkdates` holds each sentence against the revision it names.

### 3.5 What is kept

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
| `domain/article`, `application/reading` | an article, its credits, the words left out as it is shown; fetching and keeping it with its pictures |
| `infrastructure/shelf` | that reading put together: `pace`, `wikipedia`, `library` and `kept` over one folder; the same paced client for the search |
| `domain/passage`, `infrastructure/packing`, `sources` | a sentence with its revision, reading what is built in, the command that checks it |
| `domain/dates`, `ui/atlas` | the scale of years, the marks and dots along a line of time |
| `domain/letters`, `ui/keys`, `ui/spots` | finding by the start of a word, the keyboard, the places for a tap |
| `infrastructure/statefile`, `launch` | the state file; the folders, the log and the window at the start |
| `application/story` | an article's view |
| `infrastructure/picture`, `jsonkey` | pictures within limits, the settings key |
| `infrastructure/awake`, `genicon` | staying awake while fetching, the launcher icon |
| `ui/canvas`, `ui/theme` | drawing, the pure hues and the black or white that reads on each |
| `ui/screens` | the menu, toggles, About, Licence, messages and the paged story that an article is |
| `ui/reader` | the open article: its pages, its pictures read beside the loop |
| `testkit`, `archtest` | golden images, the fake screen, the stand-in Wikipedia and shelf, the guards |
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
| Words typed | letters tapped on keys | handwriting | nothing on the tablet reads writing for an app; the page says so |
| The day's facts | one sentence of the article, its date also in Wikidata | words of the app's own | a fact held twice; no sentence written by anyone but Wikipedia's authors |
| Dates for the other subjects | none | a date for all 881 | a subject has one only where its article and Wikidata state the same date |
| Storage | everything kept | a limit | the tablet has tens of gigabytes free; an article is small |
| Pictures from NASA and museums | through Wikimedia Commons | their own services | Commons states each picture's author and licence in one form |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
