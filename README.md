# CurioVault

![CurioVault's front page in landscape: eight coloured category tiles, a lead article on the astrolabe, three cards, four links and the ways to On this day and the timeline](docs/curiovault-landscape.png)

*The app's own pages, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/curiovault-portrait.png); a tap opens
[an article](docs/curiovault-article.png). The other pages:
[Find](docs/curiovault-find-landscape.png),
[On this day](docs/curiovault-day-landscape.png),
[the timeline](docs/curiovault-timeline-landscape.png) and
[one of its moments](docs/curiovault-moment-landscape.png). The pictures are
credited [below](#the-pictures-above).*

An illustrated encyclopaedia for the reMarkable Paper Pro. Each day it lays out
a new front page of eight articles, one from each category: instruments,
astronomy, archaeology, geography, microscopy, inventions, history and
extremes. They come from 881 topics picked by hand. A tap opens the whole
article with its pictures in colour. Every article it has shown stays on the
tablet for reading with no network. The articles are not built in: they
come from Wikipedia over Wi-Fi. Beside the front page it finds a subject by
its letters, tells what happened on any day of the year and sets 258 moments on
a line of time. The words are Wikipedia's and the pictures Wikimedia Commons';
both are credited in every article.

> **Commercial licences available.** CurioVault is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, Wikipedia's words and the
> pictures keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad,
who likes to come across something worth knowing.

## Who it is not for

- An unmodified tablet.
- Anyone who wants to write what they look for: letters are tapped on the
  screen's keys; handwriting is not read.
- Anyone who needs the words to be right. They are Wikipedia's as they stood
  when fetched; each article names the revision so it can be checked.

## What it does

- **A new front page every day**; "New edition" in the corner menu brings one
  at once. No topic comes back until every one in its category has been shown.
- **The next edition is fetched ahead** over Wi-Fi; once it has come, a new day needs no network.
- **Reads articles whole**, page by page, with headings, pictures, captions and
  equations written on one line. Tables, footnotes and reference sections are
  left out.
- **Find**: the letters you tap list the titles built in as you go, with no
  network. Search Wikipedia asks for anything else; an article found that way is
  kept whole; it joins neither the daily editions nor Random.
- **On this day**: 601 events, at least one for every day of the year, each told
  by one sentence of its article. They lean towards space, whose days are
  recorded best.
- **A timeline** of 258 moments from 7000 BC to 2026, a line for each category.
  A date is given only as finely as its source has it.
- **Bookmarks, recent reading and a random article**, along the foot of every page.
- **Turns with the tablet** between a landscape and a portrait layout, keeping
  the page being read.
- **Choose categories** in the corner menu turns each of the eight on or off.

It asks for no account. It sends requests for articles and pictures, five
seconds apart, plus the words you type when you tap Search Wikipedia. Each names
the app, its version and this page, as Wikipedia asks; bookmarks and recent
reading stay on the tablet. The first edition takes about two minutes to
arrive. It has no active AI in the software: the words are shown as Wikipedia has them.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words | Wikipedia's MediaWiki API |
| Pictures | Wikimedia Commons |
| Dates | Wikipedia's sentences, each date also in Wikidata |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/CurioVault/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick CurioVault and press Install.
4. Open AppLoad on the tablet and start CurioVault.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/CurioVault.git
Set-Location CurioVault
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/CurioVault.git
cd CurioVault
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
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source
- [NOTICE.md](NOTICE.md): what is built in that is not under the GPL

## The pictures above

The words shown are from Wikipedia, CC BY-SA 4.0. The pictures are from
Wikimedia Commons:

| Shown with | File | Author | Licence |
|---|---|---|---|
| Astrolabe | Khalili Collection Islamic Art sci 0430 back.jpg | Khalili Collections | CC BY-SA 3.0 IGO |
| Orion Nebula | Orion Nebula - Hubble 2006 mosaic 18000.jpg | NASA, ESA, M. Robberto (Space Telescope Science Institute/ESA) and the Hubble Space Telescope Orion Treasury Project Team | Public domain |
| Mask of Tutankhamun | CairoEgMuseumTaaMaskMostlyPhotographed.jpg | Roland Unger | Public domain |
| Giant's Causeway | Causeway-code poet-4.jpg | code poet on Flickr | CC BY-SA 2.0 |

The pictures of the app are shared under CC BY-SA 4.0 for that reason.

## Room on the tablet

CurioVault takes about 18 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Its articles and pictures are not in that figure: they are fetched and kept as you use it, the eight of each new front page among them, read or not. The 51 measured took about 3 MB each, 160 MB in all. No subject is fetched twice, so all 881 would come to roughly 2.7 GB at that rate. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open. If you mean to use it for long, about 3 GB free is a sensible amount.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

CurioVault is free and stays free: no paid tier, no licence key and nothing held
back behind a donation. If you enjoy it, a drink for the author supports the work
on this and the other free apps.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="docs/donate-large.png" alt="Donate to CurioVault" width="120"></a>

## Licence

GPL-3.0; see [LICENSE](LICENSE). The sentences built in are Wikipedia's and keep
their own terms: see [NOTICE.md](NOTICE.md). A commercial licence for my own code is also
available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).
