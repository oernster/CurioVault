# Decisions and trade-offs

The deliberate choices behind CurioVault: what was chosen, what it costs and why. This is the reasoning
in plain words; the detail is in [ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares
is recorded once, in reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## What it is

**An illustrated encyclopaedia, not a newspaper.** It shows things worth knowing on any day. News,
weather and clocks are left to the sister apps that do them, so nobody who wants one page with
everything will find it here.

**For coming across things first, for looking them up second.** The page it opens on is chosen for the
reader. That makes it good for wandering and slower than a search box for somebody with a question.

**Other people's words, whole.** Everything to read is Wikipedia's, with nothing written or summarised
by the app or by AI. The articles vary in length and in how well they are written; the app can only pass
that on.

**No promise that the words are right.** An article is shown as it stood when it was fetched, with the
revision named so that it can be checked. The reader has to do the checking.

## The daily page

**One edition a day, of eight articles.** It has an end, like a printed page, rather than being a feed.
A reader who wants more has to ask for a new edition from the menu.

**One article leads, a few have cards and the rest a line.** The page has a shape that can be taken in
at a glance. Where an article lands says how it was laid out and not how much it matters.

**An edition never changes under the reader.** It stays until its day is over or another is asked for.
If the next one cannot be fetched, the present one stays and the page can be older than today.

**The next edition is fetched as soon as one is shown.** A new day then opens with no network. Articles
are fetched that the reader may never open.

**No topic comes back until its whole category has been seen.** The order is shuffled on each tablet, so
two readers do not share a page. A favourite cannot be made to appear more often.

## The subjects

**Topics picked by hand, not Wikipedia's own random article.** A random article is mostly a stub or a
list. Each topic was checked for a proper article and a picture. The choice is one person's, it is
finite and it takes work to extend.

**Eight broad categories, each of which can be turned off.** They keep one kind of subject from filling
the page. A subject that would suit two of them sits in one; the last category left on cannot be turned
off.

## Reading and keeping

**The article whole, without its tables, footnotes and reference sections.** What is left reads from
page to page like a book. Somebody who needs the figures in a table or the source of a claim has to go
to Wikipedia.

**Equations on one line or not at all.** One that can be written on a line of text is; any other is
marked as an equation left out. The mathematics of a technical article cannot be followed here.

**Everything read is kept, with no limit.** The tablet has room for far more than anybody will read, so
nothing disappears unasked. The space comes back only by clearing the app's folder.

## Dates and events

**An event is told by one sentence of its article.** The app adds no words of its own. Some sentences
tell the story well; others only mention it.

**A date only where the article and Wikidata agree.** Two places have to state the same day before it is
shown. Most subjects therefore have no date and many good stories are missing.

**The days lean towards space.** Those are the ones recorded best, so the rule about agreement favours
them. The list is honest about its sources and uneven as history.

**A date only as fine as its source gives it.** A century stays a century and a day in the old calendar
says so. Those moments cannot be found under a day of the year.

**One line of time that gives crowded centuries more room.** Recent moments can be told apart and the
oldest still fit. The distance between two moments does not show how many years lie between them.

**The timeline and the days need no network, while their articles may.** Both open anywhere. A moment
has its picture only once its article has been kept.

## Finding

**Letters are tapped, not written.** Nothing on the tablet reads handwriting for an app and the page
says so. Typing on the glass is slower than a pen.

**The built-in subjects are searched first, with no network.** Results change with each letter. Only
titles are searched, so a word that is merely in an article finds nothing.

**Wikipedia is searched only when asked.** The words typed leave the tablet only on that tap. There are
no suggestions from outside while the reader types.

**A found article is kept but joins nothing.** It opens again from the reader's own lists and stays out
of the editions and the random choice, whose topics were all checked. Finding things does not make the
encyclopaedia grow.

**Nothing found and nothing reached are said differently.** A reader knows whether to change the words
or to look at the Wi-Fi. It costs a message for each.

**A random article falls back to one already kept.** The button does something without a network. The
reader may be given something they have read.

## Pictures

**Pictures only through Wikimedia Commons, even NASA's and the museums'.** It states maker and licence
in one form for all of them. What those collections hold and Commons does not is out of reach.

**A tall picture loses more at its foot than at its top.** Every card is filled and more of the top of
the picture stays. A few are cut in the wrong place; the article shows each whole.

## Without a network

**The first edition has to be waited for.** Articles come with the app as titles, not as text, which
keeps it small and the words recent. A tablet that has never had Wi-Fi shows the timeline and the days
but no article.

**A failed fetch waits a good while before it is tried again.** The present edition stays meanwhile.
After the Wi-Fi returns the page can take some time to notice.
