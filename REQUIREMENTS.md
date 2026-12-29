# CurioVault: Requirements

Version 1. The two mock-ups were approved on 2026-12-22, as were the ones for
eight categories that took their place. Finding, the timeline and On this day
(FR-040 to FR-070) were approved with their mock-ups on 2026-12-28. Appendix C
names the test behind each requirement.

## 1. Introduction

### 1.1 Purpose

An illustrated encyclopaedia for the reMarkable Paper Pro: a front page of
lasting knowledge that changes once a day, each article a tap away and kept
for reading with no network. Inkquirer shows today's news; this shows what
stays true.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

In scope for version 1: the front page, the article reader, eight categories
(instruments, astronomy, archaeology, geography, microscopy, inventions,
history and extremes), bookmarks, recent reading, a random article and reading
offline, as an application launched from AppLoad. Since 1.1: finding a subject by
its letters, Wikipedia's own search, a timeline and On this day.

Won't this time (later versions):

- Tags, schedules, profiles, rotation faster than daily and knowledge packs.
- Page templates per category, a panel of key facts, maps, galleries, related
  articles and trails.
- "Did You Know?": it needs facts checked one by one.
- Reading handwriting: nothing on the tablet does it for an app.
- Words of the app's own about an event: the sentence is the text.
- Found articles filed under a category by hand.

Out of scope (decided, not deferred):

- A web version, a remote settings page and logins.
- Text written or summarised by AI.
- Weather, clocks and news: InkBoard's and Inkquirer's job.
- Choosing the layout by hand: it follows the way the tablet is held (FR-020).
- Any change to the reMarkable system partition made by this application.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Category | One of the subjects articles are grouped by |
| Topic | One entry in a category's list: the title of a Wikipedia article, chosen by hand |
| Article | A topic's words, pictures and credits as fetched |
| Short description | The one-line description Wikipedia gives an article |
| Edition | The eight articles of one front page: one lead, three cards and four links |
| Kept | Stored on the tablet, readable with no network |
| Seen | Shown on an edition's front page |
| Read | Opened in the reader |
| Subject | A topic as Find lists it |
| Found article | A Wikipedia article kept through a search that is not a subject |
| Moment | One dated line of the timeline |
| Event | One dated line of On this day |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Inkquirer: REQUIREMENTS.md, whose page of stories and pictures this follows
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002
  (colours)
- `assets/example-front-page.png`, the design reference
- The approved screens, one per layout: the golden images in `internal/ui/paint/testdata`

## 2. Overall description

### 2.1 Product perspective

A third AppLoad application beside InkBoard and Inkquirer, sharing their code
through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on
xovi, one 1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a
rotation code on connecting and on every turn.

The sources, measured from a computer on 2026-12-22:

| Source | What was measured |
|---|---|
| Wikipedia, words | One request answered with the opening, the short description and the main picture's name for eight titles. Nine full articles ran from 2,971 to 14,440 words, their openings from 72 to 493 |
| Wikipedia, page HTML | "Michelson interferometer" holds 11 pictures and 11 equations, the equations as MathML |
| Wikipedia, whole edition | At five seconds apart eight articles and their front pictures took 93 seconds from a computer and 112 from the tablet; one request was refused, naming a wait of 7 seconds, then answered |
| Wikipedia, pace | Requests sent close together were refused with an answer that was not JSON; at two seconds apart the ninth request was refused, naming a wait of 8 seconds |
| Wikimedia Commons | A picture asked for by name gives its author, its licence and a copy at a width asked for. Its search answered "too busy" on both tries, so nothing here relies on it |
| NASA's image library | Answered without a key; offers an original and a thumbnail for the picture tried |
| Metropolitan Museum | Answered without a key and marks which works are in the public domain |

The eight main pictures were JPEG, PNG and WebP. Their licences were public
domain, CC BY and CC BY-SA. Openings carry pronunciations and names in other
scripts in brackets after the title.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named
  "CurioVault"; its folder is `/home/root/xovi/exthome/appload/curiovault`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a
  `replace` directive to the sibling folder; a piece a second app needs moves
  there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100%
  coverage.
- C-7: The five images in `assets/` are never changed. Anything drawn from
  them is made by the build or at start.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Wikipedia accepts a personal reader fetching at the pace in NFR-NET-002 | Maintainer | Confirmed 2026-12-22: its API etiquette sets no limit on reading, asks for requests one after another and for a User-Agent naming the client; one with no way to reach its maintainer may be blocked without notice. Decision (2026-12-22): the User-Agent gives the app's GitHub page |
| A-2 | The sources answer from the tablet as they did from a computer | Maintainer | Confirmed 2026-12-22 on the tablet: eight articles with their pictures |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't.

### 3.1 Functional requirements

#### The front page

**FR-001 Masthead** (Must)
CurioVault shall show across the top of the front page its name, the line "A
Cabinet of Knowledge and Discovery", the kraken at the left and the armillary
sphere at the right, both in shades of grey, with today's date and the
edition's number beneath.
Acceptance: the fourteenth edition on 22 December 2026 shows "Tuesday 22
December 2026" and "Edition 14".

**FR-002 Category tiles** (Must)
CurioVault shall show one tile for each chosen category beneath the masthead,
holding the category's sign on its colour and its name, in two rows that
each fill the width; a tile alone takes the place of both.
Acceptance: with every category chosen, two rows of four tiles read
Instruments, Astronomy, Archaeology and Geography, then Microscopy, Inventions,
History and Extremes; with five chosen, three tiles stand over two.

**FR-003 Category colours** (Must)
CurioVault shall mark each article on the front page's lead and links with its
category's sign on its category's colour: instruments orange, astronomy blue,
archaeology yellow, geography green, microscopy purple, inventions cyan,
history black and extremes red.
Acceptance: a test over the theme; inspection of the front page's golden
images.

**FR-004 Lead** (Must)
CurioVault shall draw the edition's lead with its picture, its title, its
short description and the start of its opening, cut at a word with an
ellipsis: under the picture in landscape, beside it in portrait, where a long
title takes up to three lines.
Acceptance: inspection of the golden images.

**FR-005 Cards** (Must)
CurioVault shall draw the edition's three cards, each with its picture, its
title in at most two lines and its short description.
Acceptance: as FR-004; no line cut through.

**FR-006 Links** (Must)
CurioVault shall draw the edition's four links, each on one line with its
title and as much of its short description as fits.
Acceptance: as FR-004.

**FR-039 Tall pictures** (Must)
When a front page picture is taller than its place, CurioVault shall take a
quarter of the height cut away off its top and the rest off its foot.
Acceptance: of a picture five times as tall as its place, the second fifth from
the top is shown; the mask of Tutankhamun shows its face in both layouts.

**FR-007 Brackets left out** (Must)
CurioVault shall leave out of the lead's opening the first bracketed aside of
its first sentence.
Acceptance: "The Crab Nebula (catalogue designations M1, NGC 1952, Taurus A)
is a supernova remnant" is drawn as "The Crab Nebula is a supernova remnant".

**FR-008 Navigation** (Must)
CurioVault shall show along the foot of the front page, of every list and of
the reader: Home, Random, Bookmarks and Recent, each a sign with its name,
then the shared corner menu's three bars.
Acceptance: a tap on each opens what it names, in both layouts.

**FR-009 Front page credit** (Must)
CurioVault shall say on the front page that the words are Wikipedia's under
CC BY-SA 4.0 and that each picture is credited with its article.
Acceptance: inspection of the golden images.

#### Editions

**FR-010 Daily edition** (Must)
When the front page is showing or is opened on a date later than its
edition's, CurioVault shall show a new edition.
Acceptance: with an edition of 22 December, opening the app at 00:01 on 23
December shows the next; opening it twice on one day shows the same one.

**FR-011 Reading not interrupted** (Must)
While an article, a list or the menu is showing, CurioVault shall not change
the edition; the change waits for the front page.
Acceptance: midnight passing in the reader leaves the page; Home then shows
the new edition.

**FR-012 New edition by hand** (Must)
When the reader chooses "New edition" in the menu, CurioVault shall show the
next edition.
Acceptance: Edition 14 becomes Edition 15 with eight other articles.

**FR-013 Choice of articles** (Must)
CurioVault shall fill an edition from the chosen categories in turn, taking in
each the topics not yet seen, in an order shuffled once per tablet, with no
topic twice in one edition.
Acceptance: with a fixed shuffle and all eight categories, an edition holds one
article from each; with three, three articles from two categories and two from
the third; the category that starts
moves on by one each edition.

**FR-014 Every topic before a repeat** (Must)
When a chosen category has no unseen topic left, CurioVault shall treat all of
that category's topics as unseen and shuffle them again.
Acceptance: with nine topics in one chosen category, no topic returns within
the first edition; the second edition holds the ninth.

**FR-015 Next edition fetched ahead** (Must)
When an edition is shown, CurioVault shall fetch the articles and pictures of
the next one and keep them.
Acceptance: with the network off from then on, the next day's edition is shown
whole.

**FR-016 Topic that cannot be fetched** (Must; the failure path of FR-015)
If a topic's words cannot be fetched, then CurioVault shall take the
category's next unseen topic in its place, leave the failed one unseen and
log it.
Acceptance: with one title answering HTTP 404, the edition still holds eight
articles.

**FR-017 No next edition** (Must; the failure path of FR-010 and FR-012)
If the next edition is not wholly kept and cannot be fetched, then CurioVault
shall keep the present edition on screen, say in red in place of the line
beneath its name that no new edition could be fetched and try again every 30 minutes.
Acceptance: with the network off and nothing fetched ahead, a new day shows
yesterday's edition and the line; the network returning brings the new one.

**FR-018 First start with no network** (Must)
If nothing is kept and nothing can be fetched, then CurioVault shall show a
screen saying that it needs Wi-Fi for its first edition, with the menu button.
Acceptance: a first run against a dead network shows the screen; Close works.

**FR-019 No picture** (Must)
If an article's picture is missing, cannot be fetched or decoded or has no
licence stated, then CurioVault shall draw the article without it and give its
space to the words.
Acceptance: a golden image of an edition whose lead and one card have none.

#### Turning

**FR-020 Layout follows the tablet** (Must)
When AppLoad reports a rotation, CurioVault shall draw whatever is showing
again in the landscape layout for codes 1 and 2 and in the portrait layout
for codes 0 and 3, as InkBoard and Inkquirer do. Taps from then on are read
against that layout.
Acceptance: a test per screen turning a fake screen and then tapping a control
of the new layout.

**FR-021 Turning keeps the place** (Must)
When the layout changes, CurioVault shall keep the edition, the article and
its page, else show the article's last page.
Acceptance: page 3 of an article stays page 3; page 9 of 9 shows page 7 where
the new layout has 7.

#### Reading

**FR-022 Open an article** (Must)
When the reader taps a lead, a card, a link or a line in a list, CurioVault
shall show that article in the reader.
Acceptance: a tap on the lead's picture opens the lead.

**FR-023 The reader** (Must)
CurioVault shall show an article page by page: its title, its short
description, its words in order under their headings and each picture whole
with its caption, with Next, Previous and Back.
Acceptance: golden images of a first page and of a page with a picture, in
each layout; no heading alone at the foot of a page.

**FR-024 Parts left out** (Must)
CurioVault shall leave out of an article its reference marks, information
boxes, tables, navigation boxes and the sections See also, Notes, References,
Sources, Bibliography, Further reading and External links.
Acceptance: a sample page holding each shows none of them.

**FR-025 Equations** (Must)
CurioVault shall write an equation as one line of text read from its MathML:
fractions with a slash, powers with a raised figure where the font has one and
"^" where it has not.
Acceptance: the MathML of Δφ = 2πΔL/λ reads "Δφ = 2πΔL/λ".

**FR-026 Equation that cannot be written** (Must; the failure path of FR-025)
If an equation holds a part FR-025 does not cover, then CurioVault shall write
"[equation]" in its place and log the article's title.
Acceptance: a matrix gives "[equation]" and the words around it are whole.

**FR-027 Letters the font lacks** (Must)
CurioVault shall leave out a run of letters its font cannot draw, along with
brackets left empty by it.
Acceptance: an opening with a name in Arabic script is drawn with no boxes and
no empty brackets.

**FR-028 Article credits** (Must)
CurioVault shall end each article with its credits: the Wikipedia article's
title, address and revision with CC BY-SA 4.0, then each picture's author and
licence.
Acceptance: the last page of a sample article names all of them; an article
whose picture gives no author says "author not stated".

**FR-029 Back** (Must)
When the reader taps Back in an article, CurioVault shall show the screen the
article was opened from, unchanged.
Acceptance: Back from an article opened in Bookmarks shows Bookmarks on the
same page.

#### Finding again

**FR-030 Category list** (Must)
When the reader taps a category tile, CurioVault shall list that category's
kept articles by title, a page at a time.
Acceptance: a tap on Astronomy lists only astronomy articles, A to Z.

**FR-031 Random** (Must)
When the reader taps Random, CurioVault shall open an article of a chosen
category that is not on the present front page, from the kept ones when the
network cannot be reached.
Acceptance: with the network off and one such article kept, Random opens it;
with none kept, a line says so and the screen stays.

**FR-032 Bookmarks** (Must)
When the reader taps the bookmark sign in an article, CurioVault shall add the
article to Bookmarks, else take it out if it is there; it shall save the change.
Acceptance: a bookmark is there after a restart; a second tap removes it.

**FR-033 Bookmark not saved** (Must; the failure path of FR-032)
If the bookmark cannot be saved, then CurioVault shall say so on the screen,
keep it until the app closes and log the reason.
Acceptance: with the folder read-only, the line is shown.

**FR-034 Recent** (Must)
When the reader taps Recent, CurioVault shall list the articles read, the
latest first, each once.
Acceptance: reading A, B then A lists A, B.

**FR-035 Empty list** (Must)
If a list has nothing in it, then CurioVault shall say so in words that tell
the reader how to fill it.
Acceptance: Bookmarks with none reads "No bookmarks yet. Tap the bookmark sign
in an article to keep it here."

#### Finding a subject

**FR-040 The way to Find** (Must)
CurioVault shall show Find in the foot of every page, between Random and Bookmarks.
Acceptance: a tap on Find opens the Find page from the front page, a list and an article,
in both layouts.

**FR-041 Letters tapped** (Must)
When the reader taps a key of the shared keyboard with the pen or a finger, CurioVault
shall list the subjects and found articles with a word that starts with the letters
typed, A to Z, each with its sign, its short description if one is held and the word Kept
if it is kept.
Acceptance: "mag" lists eight subjects, Cavity magnetron first and Small Magellanic Cloud
last; "gala" finds Galápagos Islands.

**FR-042 No claim of reading handwriting** (Must)
While nothing is typed, CurioVault shall say on the Find page that letters are tapped and
that handwriting is not read.
Acceptance: the line stands in both layouts; no other page says that writing is read.

**FR-043 No subject of that name** (Must; the failure path of FR-041)
If no title answers, then CurioVault shall say so in words with the letters typed and
keep Search Wikipedia on the page.
Acceptance: "zzz" shows "No subject has a word starting with zzz." and the button.

**FR-044 Found before** (Should)
While nothing is typed, CurioVault shall list the found articles kept, the latest first.
If there are none, then it shall leave out the heading.
Acceptance: two found and read are listed latest first; a new tablet shows no heading.

**FR-045 A subject opened from Find** (Must)
When the reader taps a row, CurioVault shall open the article as a tap on the front page
does: from what is kept, else fetched and kept.
Acceptance: Magna Carta opens with the network off once kept; it is then first in Recent.

**FR-046 Search Wikipedia** (Must)
When the reader taps Search Wikipedia, CurioVault shall send the typed letters to
Wikipedia's own search with nothing else of the reader's. It shall list the titles in the
order given, each with Wikipedia's short description, with pages that only list meanings
left out.
Acceptance: against a recorded answer for "sundial", Sundial is first with its category's
sign, Sundial (weapon) second with the glass; a title with no short description has none.

**FR-047 More results** (Should)
When the reader taps Next, CurioVault shall show the next results, asking Wikipedia for
more only when those in hand are used up. Next is shown only while there are more.
Acceptance: a recorded answer of 50 gives four pages in landscape from one request.

**FR-048 Wikipedia not reached** (Must; the failure path of FR-046)
If Wikipedia cannot be reached, then CurioVault shall say "Not searched: Wikipedia could
not be reached.", list the titles held that answer, say which are kept and offer Try again.
Acceptance: with the network off "sundial" shows that line and Sundial, never "nothing found".

**FR-049 Wikipedia busy** (Must; the failure path of FR-046)
If Wikipedia answers that its search is too busy, then CurioVault shall say "Wikipedia's
search is busy." and offer Try again; it shall never say that nothing was found.
Acceptance: a recorded `cirrussearch-too-busy-error`, which comes with HTTP 200, shows it.

**FR-050 Nothing found** (Must)
If Wikipedia answers with no article, then CurioVault shall say "Wikipedia has no article
for" with the letters typed.
Acceptance: a recorded answer with no result shows the line and Back.

**FR-051 A found article is kept** (Must)
When the reader taps a result, CurioVault shall fetch the whole article as it does a
subject, keep it, open it, add it to Recent and let it be bookmarked.
Acceptance: Analemmatic sundial opens with the network off after a restart and is in
Recent; bookmarked, it is in Bookmarks.

**FR-052 A found article joins no category** (Must)
CurioVault shall not put a found article in an edition, in a category's list or behind
Random. If its title is a subject, then the subject is what opens.
Acceptance: a found article is kept with no category, which editions, lists and Random
choose by.

**FR-053 A found article that cannot be fetched** (Must; the failure path of FR-051)
If the article cannot be fetched whole, then CurioVault shall say so, keep nothing of it
and return to the results.
Acceptance: a fetch cut off half way leaves no file and no line in Recent.

**FR-071 Words that cannot be saved** (Must)
If an article or an edition came but could not be saved on the tablet, then CurioVault shall say that it was not
saved and ask whether the tablet is full; it shall not name the network as the cause.
Acceptance: with a store that refuses to save, the first start shows "CurioVault could not save"; a later new
edition and an article show "Not saved: is the tablet full?".

#### The timeline

**FR-054 The way to the timeline** (Must)
CurioVault shall show a Timeline button on the front page with the number of moments and
the first and last year held.
Acceptance: the numbers on the button equal those counted from the data.

**FR-055 One line a category** (Must)
CurioVault shall draw each category's moments as red marks on a line of its own, all on
one scale of years whose steps are named, with the listed moments marked by yellow dots.
A key on the page shall tell what a red mark and a yellow dot are.
Acceptance: eight lines hold 258 marks; the dots on the page equal the moments listed,
those too close to part drawn as one with their number.

**FR-056 One category alone** (Should)
When the reader taps a category's line, CurioVault shall list only its moments; a second
tap lists all again.
Acceptance: Microscopy lists four moments; the chosen line is drawn white on black.

**FR-057 One moment** (Must)
When the reader taps a listed moment, CurioVault shall show its date, what sort of moment
it is, one whole sentence of the article with the article's name and revision, where it
stands among the others and a way to the article.
Acceptance: all 258 pages fit in both layouts, with a picture and without.

**FR-058 A date as fine as its source** (Must)
CurioVault shall show a moment's date only as finely as its sentence and Wikidata both
state it: a day, a month, a year or "about".
Acceptance: Europa shows 1610 only; a test holds each date against its own sentence.

**FR-059 One sort of moment is not another** (Must)
CurioVault shall name the sort of moment as the sentence does (published, patented,
discovered) and shall never say invented for one of the others.
Acceptance: Napier's bones reads "published".

**FR-060 Old calendar told** (Must)
If a day is given in the Julian calendar, then CurioVault shall say so beside it and shall
not lead from it to On this day.
Acceptance: the ten such moments carry the words; none has the button.

**FR-061 A picture only if held** (Must)
If the article is not kept, then CurioVault shall show the moment with no picture and no
empty box.
Acceptance: a new tablet shows Orion Nebula's moment in words alone.

#### On this day

**FR-062 The way to today** (Must)
CurioVault shall show an On this day button on the front page with the year and title of
the first event of the tablet's own date.
Acceptance: on 22 December it names 1964 and the Lockheed SR-71 Blackbird.

**FR-063 The day's events** (Must)
When the reader opens a day, CurioVault shall list its events by year, each with its
category's sign, the article's title and one whole sentence that states the date.
Acceptance: all 366 days fit in both layouts, with nothing cut.

**FR-064 Another day** (Must)
CurioVault shall offer the day before, the day after and a month's page of days with the
number of events on each. On a day other than today it shall offer a way back to today.
Acceptance: from 28 February the next day is 29 February; from 31 December, 1 January.

**FR-065 An event's article** (Must)
When the reader taps an event, CurioVault shall open its article: a subject as FR-045
says, any other as a found article (FR-051).
Acceptance: Deimos (moon) opens, is kept and is in Recent. With the network off, a line
says that it could not be fetched and the day stays.

**FR-066 Every day has an event** (Must)
What is built in shall hold at least one event for each of the 366 days.
Acceptance: a day left without one fails the gate, which the build runs first.

**FR-067 A day with nothing held** (Should; the failure path of FR-063)
If a day's events cannot be read, then CurioVault shall say "Nothing is held for this day."
and offer the nearest days that have some; it shall never guess.
Acceptance: a test with data missing a day shows the words and two buttons that work.

**FR-068 The day turns** (Should)
When the date changes while a day's page or the front page shows, CurioVault shall draw
it again for the new date.
Acceptance: with a set clock past midnight, 22 December is no longer called today.

#### What is built in

**FR-069 Two sources for each date** (Must)
The data shall hold, for each moment and event, the sentence, the article, its revision
and the Wikidata item and property. The gate shall refuse a line whose sentence does not
state the date; a command shall refuse one that is not on the page of its revision.
Acceptance: one digit changed in a sentence fails both.

**FR-070 Credit** (Must)
CurioVault shall name Wikipedia with CC BY-SA 4.0 and Wikidata with CC0 at the foot of
each page that shows them; NOTICE.md shall say that the GPL does not cover the sentences.
Acceptance: the golden images of a day, the timeline and a moment show the line.

#### The menu

**FR-036 Corner menu** (Must)
CurioVault shall offer in the shared corner menu, which opens over the page showing: Back, New
edition, Choose categories, About, Licence and Close CurioVault.
Acceptance: Close returns to the tablet's interface; a minute with no choice
shows the screen as it was.

**FR-037 Choose categories** (Must)
When the reader taps a category on the Choose categories screen, CurioVault
shall turn it off if it was chosen, else on; it shall save the choice. The present
edition stays; the next one follows the choice.
Acceptance: with astronomy off, the next edition holds none; its tile goes at
once; the choice is there after a restart.

**FR-038 Last category kept** (Must; the failure path of FR-037)
If the reader taps the only category still chosen, then CurioVault shall leave
it chosen and say "At least one category stays on."
Acceptance: as Inkquirer's last source.

### 3.2 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme, as InkBoard's |
| NFR-COLOUR-002 | Text and signs on a colour are black or white, whichever has the higher WCAG 2 contrast with it | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: each category also has a sign and a name | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | What is read is no smaller than 52 px; dates, marks, figures and side notes are 34 to 48 px; credits, captions and the scale of a line of time are never below 30 px | The size tables in `ui/layout` and `ui/paint` |
| NFR-SPEED-001 | Find, a day, a month, the timeline and a moment each show within 2 seconds of the tap that asks for them, with nothing to fetch | `tests/speed` on the tablet |
| NFR-START-001 | With an edition kept, the front page shows within 5 seconds of launch, before any fetch | Stopwatch on the tablet |
| NFR-NET-001 | Each fetch gives up after 20 seconds | A test against a server that never answers |
| NFR-NET-002 | Requests to one source start at least 5 seconds apart, one at a time | A test with an injected clock |
| NFR-NET-003 | When a source refuses and names a wait of up to a minute, the request is sent again after it, at most twice; any other refusal (HTTP 429, HTTP 503, an answer of the wrong kind) is not retried within 30 minutes, nor within a longer wait the source names. The reader's own tap on Try again may ask the search again when its answer was "too busy", which is not a refusal | A test counting requests |
| NFR-AWAKE-001 | While an edition, a picture or a random article is being fetched the tablet is kept from sleeping, for at most 30 seconds after the last of them ends; a retry (FR-017) and a new day (FR-010) are told by the clock, which goes on while it sleeps | Tests with a counted hold and an injected clock; the tablet's own sleep record during a fetch |
| NFR-PIC-001 | No picture over 8 MiB or 4096 px a side is decoded, the shared module's limits; pictures are asked for at 1280 px wide, else at their own width when that is less | Tests with an oversize body and a forged header |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures and the words of a search the reader asks for, each naming the app, its version and its public page, with nothing about the reader | `TestTheAppNamesItselfAndItsPage`; review of every request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that Wikipedia's words are right. The reader names the revision
shown so it can be checked.

### 3.3 External interfaces

- Wikipedia's MediaWiki API with its search; its page HTML; Wikimedia
  Commons by picture name.
- Pictures by NASA and by museums come through Wikimedia Commons, which holds
  them with their author and licence. Decision (2026-12-22): neither NASA's
  image library nor the Metropolitan Museum is asked directly, since no topic
  in the lists needs it.
- AppLoad's qtfb protocol through the shared module.

### 3.4 Data requirements

- **Topic lists:** built into the app, one per category, at least 80 topics
  each: 640 topics fill 80 editions. Each entry holds a Wikipedia title and
  optionally a picture to use in place of the article's own, written
  "Title | File name.jpg" with the file's name on Wikimedia Commons. A topic
  whose article has the same main picture as another's names one of its own,
  so no picture is on a front page twice; five do (measured 2026-12-26).
- **List check:** a command run by the maintainer reads every topic and
  reports any with no article, no opening or no picture with a stated licence.
- **Dated sentences:** 601 events and 258 moments, each one sentence of an
  article at a named revision whose date Wikidata also states. They lean towards
  space, whose days Wikidata records best.
- **Short descriptions:** one for each of 880 of the 881 topics; one has none.
- **Kept articles** stay until the reader removes the app's folder; there is no
  storage limit.
- **State:** the present edition and its number, the shuffled order, what has
  been seen, history and bookmarks. The categories turned off are in the
  settings file, stored as off so that one added later starts chosen.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. The sentences built in are Wikipedia's, CC BY-SA
4.0; the dates beside them are Wikidata's, CC0
(<https://www.wikidata.org/wiki/Wikidata:Licensing>). NOTICE.md says so.
Wikipedia's words are CC BY-SA 4.0 and are
shown as written but for the parts FR-007, FR-024, FR-026 and FR-027 leave out;
pictures carry their own licences (FR-028). Tests use
sample text and generated pictures. The only articles and pictures the
repository shows are those on the README's pictures of the app, credited
there.

### 4.2 Localisation

English only. Dates follow the tablet's own time zone.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a source
changing its form, which shows as an edition that cannot be fetched (FR-017)
rather than a blank page.

## Appendix A: Where this differs from the design reference

| Reference | Here | Why |
|---|---|---|
| Ivory paper, brass and muted colours | White paper and pure colours | Muted shades read as grey on this panel (InkBoard NFR-COLOUR-002) |
| Eight categories in a row | Two rows of four | Labels stay at reading size |
| Sunrise and sunset | Left out | InkBoard's job |
| Did You Know | Left out | See 1.3 |
| Categories and Settings buttons | Tiles and the corner menu | The other apps' menu |
| Brush-cut masthead lettering | DejaVu Serif | The shared module's face |

## Appendix B: Open questions

None.

## Appendix C: Traceability

The test that fails when the requirement breaks. Paths are under `internal`.

| Requirement | Test |
|---|---|
| FR-001 to FR-009 | `ui/layout`: `TestTheTilesFillTheirBlock`, `TestTheLeadsWordsStayInItsBox`; `ui/paint`: `TestTheFrontPageMatchesItsGoldens`, `TestEveryWordFitsItsPlace`; `application`: `TestTheFrontPageIsWorded`; the shared `TestTheFirstAsideIsLeftOut`; `ui/app`: `TestTheWaysAround` |
| FR-010 to FR-012 | `domain`: `TestAnEditionIsDueOnALaterDate`; `ui/app`: `TestEachDayBringsAnEdition`, `TestReadingIsNotInterrupted`, `TestANewEditionByHand` |
| FR-013, FR-014 | `domain`: `TestAnEditionTakesTheCategoriesInTurn`, `TestEveryTopicShowsBeforeOneReturns` |
| FR-015, FR-016 | `application`: `TestAnEditionIsFetchedAndKept`, `TestTheBodiesPicturesAreKept`; `domain`: `TestARefusedTopicStaysUnseen` |
| FR-039 | `ui/paint`: `TestATallPictureKeepsMoreOfItsTop`; the shared `TestATallPictureCanKeepMoreOfItsTop` |
| FR-017, FR-018 | `ui/app`: `TestANewEditionByHand`, `TestAnEditionDueWhileARetryWaits`, `TestAFirstStartWithNoNetwork` |
| FR-019 | `ui/paint`: `TestTheFrontPageMatchesItsGoldens`; `ui/app`: `TestAnArticlesPictures`, `TestAFrontPictureIsTriedAgain`; the shared `TestAPictureThatCannotBeShown` |
| FR-020, FR-021 | `ui/app`: `TestTurningKeepsThePlace`, `TestAListKeepsItsPage` |
| FR-022, FR-023, FR-029 | `ui/app`: `TestTheWaysAround`; `ui/paint`: `TestAnArticleMatchesItsGoldens`; the shared `TestAHeadingIsNeverAloneAtTheFootOfAPage` |
| FR-024 to FR-026 | the shared `infrastructure/wikipedia`: `TestThePartsLeftOut`, `TestEquationsReadOnOneLine`, `TestAnEquationThatCannotBeWritten` |
| FR-027, FR-028 | the shared `TestLettersTheFontLacksAreLeftOut`; `application`: `TestAnArticleIsWordedWithItsCredits` |
| FR-030 to FR-035 | `ui/app`: `TestTheWaysAround`, `TestRandom`, `TestWhatIsNotKeptIsSaid`; `application`: `TestTheLists`, `TestBookmarksAndRecent`; `ui/paint`: `TestAListMatchesItsGoldens` |
| FR-036 to FR-038 | `ui/app`: `TestChoosingCategories`, `TestTheRunEnds`; `application`: `TestTheChoiceOfCategories`; `ui/paint`: `TestTheSharedScreensMatchTheirGoldens` |
| FR-040 to FR-045 | `application`: `TestLettersFindWhatIsHeld`, `TestWhatWasFoundBeforeIsListed`; `domain`: `TestSubjectsAreFoundByTheirWords`; `ui/app`: `TestFindingASubject`; `ui/paint`: `TestThePageThatFindsMatchesItsGoldens` |
| FR-046 to FR-050 | `infrastructure/search`: `TestTheAnswerIsReadInItsOrder`, `TestWhatIsNotAnAnswerIsToldApart`; `application`: `TestASearchGoesOn`, `TestAFailedSearchSaysWhy`; `ui/app`: `TestSearchingWikipedia`, `TestASearchThatFails`; `ui/paint`: `TestResultsMatchTheirGoldens` |
| FR-051 to FR-053 | `application`: `TestAnArticleIsHadByItsTitle`; `ui/app`: `TestSearchingWikipedia`, `TestAnArticleThatCannotBeHad` |
| FR-054 to FR-061 | `application`: `TestTheFrontPageLeadsToWhatHappened`, `TestTheTimeline`, `TestAMomentsPage`, `TestAMomentWithoutItsArticle`; `domain`: `TestADateIsWrittenAsFinelyAsItIsKnown`, `TestADayOfTheOldCalendarLeadsToNone`; `ui/app`: `TestTheTimelineAndItsMoments`; `ui/paint`: `TestTheTimelineMatchesItsGoldens`, `TestAMomentMatchesItsGoldens`; `tests/fit` |
| FR-062 to FR-068 | `application`: `TestADaysPage`, `TestAMonthsPage`; `domain`: `TestTheDaysGoRound`, `TestADayWithNothingIsTold`; `infrastructure/known`: `TestWhatIsBuiltInIsWhole`; `ui/app`: `TestTheDays`, `TestADayEnds`; `ui/paint`: `TestTheDaysMatchTheirGoldens`; `tests/fit` |
| FR-071 | `application`: `TestWhyAnEditionIsMissing`; `ui/app`: `TestATabletThatCannotSaveAnEdition`; the shared `TestAnArticleThatCannotBeSavedSaysSo` |
| FR-069, FR-070 | `infrastructure/known`: `TestEveryDateIsInItsSentence`; `domain`: `TestASentenceStatesItsDate`; `cmd/checkdates`, run by hand; the golden images |
| NFR-SPEED-001 | `tests/speed`, timed on the tablet 2026-12-28: each page in 0.06 to 0.5 seconds; all that is built in read in 0.2 |
| NFR-COLOUR | `ui/theme`: `TestEveryCategoryHasItsColour`; the shared `qtfb` and `theme` tests |
| NFR-LEGIBLE-001 | review of the size table in `ui/layout` |
| NFR-START-001 | timed on the tablet, 2026-12-22: 3 seconds of the app's own work before the first page |
| NFR-NET | the shared `infrastructure/pace`: `TestASilentServerIsGivenUpOn`, `TestRequestsToOneHostArePartedByTheGap`, `TestAShortWaitIsWaitedOut`, `TestARefusalIsLeftAlone` |
| NFR-AWAKE-001 | `ui/app`: `TestTheTabletIsHeldAwakeWhileFetching`, `TestANewEditionByHand`; the shared `awake` tests |
| NFR-PRIV-001 | the root's `TestTheAppNamesItselfAndItsPage` |
| NFR-PIC-001, NFR-DATA-001, NFR-LOG-001 | the shared module's `picture`, `atomic` and `runtime` tests |
| 3.4 Topic lists | `infrastructure/topics`: `TestTheListsAreLongAndHoldNoTopicTwice`, `TestNoPictureIsNamedTwice`; `cmd/checktopics`, run by hand |
