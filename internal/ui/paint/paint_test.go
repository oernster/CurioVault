package paint

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault"
	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
)

var layouts = map[string]layout.Geometry{"landscape": layout.Landscape, "portrait": layout.Portrait}

func painterIn(t *testing.T, g layout.Geometry) *Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	about, err := screens.NewAbout(curiovault.Manifest, curiovault.Logo)
	if err != nil {
		t.Fatal(err)
	}
	emblems, err := NewEmblems(curiovault.Kraken, curiovault.Astrolabe)
	if err != nil {
		t.Fatal(err)
	}
	return New(g, fonts, about, emblems)
}

// generated is a generated picture: a sky over a field in a dark frame.
func generated(w, h int) image.Image {
	const frame = 12
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{uint8(90 + 90*x/w), uint8(140 + 70*y/h), 220, 0xff}
			if y > 2*h/3 {
				c = color.RGBA{60, uint8(120 + 60*x/w), 50, 0xff}
			}
			if x < frame || y < frame || x >= w-frame || y >= h-frame {
				c = color.RGBA{20, 20, 20, 0xff}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

const words = "A sample device measures how far apart two sample points are by comparing them with a rule of known length, which its maker marked by hand along one edge."

func entry(name, short, category string) domain.Entry {
	return domain.Entry{Topic: domain.Topic{Title: name, Category: category}, Name: name, Short: short}
}

func sampleFront() application.Front {
	f := application.Front{Date: "Wednesday 30 September 2026", Edition: "Edition 888", Tiles: domain.Categories}
	for _, e := range []domain.Entry{
		entry("Sample nebula", "Cloud of gas and dust in a sample constellation", "astronomy"),
		entry("Sample device", "Instrument for measuring sample lengths by eye and by hand", "instruments"),
		entry("Mechanism of the sample wreck", "Ancient geared device found in a sample wreck by divers", "archaeology"),
		entry("Electroencephalographs", "A word longer than a card is wide", "astronomy"),
		entry("Sample reef", "Reef off a sample coast", "geography"),
		entry("Sample stone", "Stone bearing one text in three sample scripts, which let the oldest of them be read", "archaeology"),
		entry("Sample printing press", "Device for printing sample pages evenly", "inventions"),
		entry("Sample charter", "Charter", "history"),
	} {
		f.Items = append(f.Items, application.Item{Entry: e, Opening: strings.Repeat(words+" ", 3)})
	}
	return f
}

// held are the front page's pictures, all at hand but those at missing.
func held(p *Painter, missing ...int) []Picture {
	out := make([]Picture, domain.Pictured)
	for i := range out {
		out[i].Image = Fitted(generated(960, 720), p.FrontPicture(i, domain.Picture{Width: 960, Height: 720}).Size())
	}
	for _, i := range missing {
		out[i] = Picture{}
	}
	return out
}

// FR-001 to FR-009, FR-017, FR-019: the front page in each layout, inspected
// against its mock-up; without a lead's and a card's picture, five
// categories chosen; with its pictures on their way, a note, a long title and
// one category.
func TestTheFrontPageMatchesItsGoldens(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "front-"+name, p.Front(sampleFront(), "", held(p)))
		bare := sampleFront()
		bare.Tiles = domain.Categories[:5]
		testkit.Golden(t, "front-"+name+"-bare", p.Front(bare, "", held(p, 0, 2)))
		waiting := sampleFront()
		waiting.Tiles = domain.Categories[:1]
		waiting.Items = waiting.Items[:6]
		waiting.Items[0].Name = "Sample national park of the long and winding name that goes on"
		pending := make([]Picture, domain.Pictured)
		for i := range pending {
			pending[i].Pending = true
		}
		testkit.Golden(t, "front-"+name+"-pending", p.Front(waiting, application.NoteNoEdition, pending))
	}
}

// FR-030, FR-035: a list's last page and a list with nothing in it.
func TestAListMatchesItsGoldens(t *testing.T) {
	l := application.List{Title: "Astronomy"}
	for i := range 28 {
		c := domain.Categories[i%len(domain.Categories)]
		l.Entries = append(l.Entries, entry(fmt.Sprintf("Sample article %d", i+1), "Short description that runs on past the far edge of the page it is listed on, whichever way the tablet is held", c.Key))
	}
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "list-"+name, p.List(l, 1, "", screens.NoControl))
		testkit.Golden(t, "list-"+name+"-empty", p.List(application.List{Title: application.BookmarksTitle, Empty: "No bookmarks yet. Tap the bookmark sign in an article to keep it here."}, 0, application.NoteNoArticle, layout.NavBookmarks))
		if from, to := p.OnPage(28, p.ListPages(28)-1); to != 28 || from >= to {
			t.Errorf("%s: the last page holds %d to %d", name, from, to)
		}
		if p.ListPages(0) != 1 {
			t.Errorf("%s: an empty list has no page", name)
		}
	}
}

func sampleReading() application.Reading {
	r := application.Reading{Entry: entry("Sample device", "Instrument for measuring sample lengths", "instruments")}
	r.View.Title = r.Name
	para := story.Block{Text: words + " " + words}
	r.View.Body = []story.Block{
		{Size: image.Pt(960, 720), Picture: generated(960, 720), Caption: "A generated picture of a field under a sky."},
		para, para, {Text: "History", Heading: true}, para, {Text: "E = mc², H₂O and Δφ = 2πΔL/λ."}, para, para,
		{Size: image.Pt(600, 900), Caption: "A picture on its way."}, para,
	}
	return r
}

// FR-023, FR-032: an article's first page and one with a picture on its way,
// marked; one with a long title and a note.
func TestAnArticleMatchesItsGoldens(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		r := sampleReading()
		l := p.Lay(r.View)
		testkit.Golden(t, "article-"+name, p.Article(r, l, 0, "", false))
		at := 0
		for !l.Holds(at, 8) {
			at++
		}
		testkit.Golden(t, "article-"+name+"-picture", p.Article(r, l, at, "", true))
		r.View.Title = strings.Repeat("A title too long for one line of the page ", 3)
		testkit.Golden(t, "article-"+name+"-long", p.Article(r, p.Lay(r.View), 0, application.NoteNotSaved, true))
	}
}

// FR-018, FR-036, FR-037: the menu, a message and the choice of categories.
func TestTheSharedScreensMatchTheirGoldens(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "menu-"+name, p.Menu(p.newFrame().Img))
		testkit.Golden(t, "message-"+name, p.Message("CurioVault needs Wi-Fi", "Sample detail of what is being waited for, long enough to wrap onto a second line of the screen."))
		testkit.Golden(t, "categories-"+name, p.Toggles(CategoriesTitle, domain.CategoryNames(), []bool{true, false, true, true, true, false, true, true}, application.NoteKeepOne))
		if p.Shared().Width != g.Width || p.Geometry().Width != g.Width {
			t.Errorf("%s: another layout's geometry", name)
		}
		about := p.About(screens.About{Title: "T"})
		v := story.View{Title: "T", Body: []story.Block{{Text: words}}}
		if p.StoryPages(v) != 1 || p.Licence(v, 0).Rect != about.Rect || p.Choices("T", []string{"One"}, 0).Rect != about.Rect {
			t.Errorf("%s: a shared screen has another size", name)
		}
	}
}

// Nothing worded is wider than its place: the controls stay clear of each
// other whichever is bold, as do the notes, the buttons, the date beside the
// edition and the page count.
func TestEveryWordFitsItsPlace(t *testing.T) {
	const apart = 24
	for name, g := range layouts {
		p := painterIn(t, g)
		c := canvas.New(p.fonts, 1, 1)
		for marked := screens.NoControl; marked < layout.NavControls; marked++ {
			cells := p.NavCells(marked)
			for i, r := range cells {
				next := g.MenuControl.Min.X
				if i+1 < len(cells) {
					next = cells[i+1].Min.X
				}
				if next-r.Max.X < apart {
					t.Errorf("%s: %q ends %d before what follows", name, navLabels[i], next-r.Max.X)
				}
			}
		}
		room := g.Right - layout.Margin
		notes := []string{application.NoteUnread, application.NoteSettings, application.NoteNotSaved, application.NoteNoEdition,
			application.NoteNoRandom, application.NoteNoArticle, application.NoteFetching, application.NoteFindingMore, reading.SaysNotKept}
		for _, n := range notes {
			if w := c.TextWidth(n, layout.ReadPx, true); w > room-2*(layout.EmblemSide+5) {
				t.Errorf("%s: note %q is %d wide", name, n, w)
			}
		}
		if w := c.TextWidth("Wednesday 30 September 2026", layout.ReadPx, false) + c.TextWidth("Edition 88888", layout.ReadPx, false); w+apart > room {
			t.Errorf("%s: the date runs into the edition", name)
		}
		if w := c.TextWidth(application.FrontCredit, layout.CreditPx, false); w > room {
			t.Errorf("%s: the credit is %d wide", name, w)
		}
		if w := c.TextWidth(screens.PageCountSample, screens.StoryPx, false); w+apart > g.Reader.StoryPageCount.Dx() {
			t.Errorf("%s: the page count is %d wide in %d", name, w, g.Reader.StoryPageCount.Dx())
		}
		for label, r := range map[string]image.Rectangle{screens.BackLabel: g.Reader.StoryBack, screens.PrevLabel: g.Reader.StoryPrev, screens.NextLabel: g.Reader.StoryNext} {
			if w := c.TextWidth(label, screens.StoryButtonPx, true); w+apart > r.Dx() {
				t.Errorf("%s: %q is %d wide in %d", name, label, w, r.Dx())
			}
		}
		for _, label := range p.menuLabels() {
			if w := c.TextWidth(label, screens.MenuPx, true); w > screens.MenuRoom {
				t.Errorf("%s: %q is %d wide", name, label, w)
			}
		}
		for i, cat := range domain.Categories {
			r := g.Tile(i, len(domain.Categories))
			w, space := c.TextWidth(cat.Name, layout.ReadPx, true), r.Dx()-r.Dy()
			if g.Tiles.NameUnder {
				w, space = c.TextWidth(cat.Name, layout.ReadPx, false), r.Dx()
			}
			if w+apart > space {
				t.Errorf("%s: %q is %d wide in its tile", name, cat.Name, w)
			}
		}
	}
}

// Every letter a raised or lowered figure is written with is in the fonts;
// one no font has is not.
func TestTheFontsHaveTheLettersUsed(t *testing.T) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has := Has(fonts)
	for _, r := range "éθπ√≈−×⋅•…" {
		if !has(r) {
			t.Errorf("no style has %q", r)
		}
	}
	if has('漢') {
		t.Error("the fonts claim a letter they lack")
	}
}

func TestAnEmblemThatCannotBeReadIsLeftOut(t *testing.T) {
	if e, err := NewEmblems([]byte("no"), curiovault.Astrolabe); err == nil || e.Left != nil {
		t.Errorf("a left emblem was read from nothing: %v", err)
	}
	e, err := NewEmblems(curiovault.Kraken, nil)
	if err == nil || e.Left == nil || e.Right != nil {
		t.Errorf("a right emblem was read from nothing: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	New(layout.Portrait, fonts, screens.About{}, e).Front(sampleFront(), "", nil)
}

// FR-039: of a picture five times as tall as its place, the second fifth from
// the top is shown.
func TestATallPictureKeepsMoreOfItsTop(t *testing.T) {
	t.Parallel()
	const side, fifths = 100, 5
	tall := image.NewRGBA(image.Rect(0, 0, side, side*fifths))
	for y := range side * fifths {
		for x := range side {
			tall.Set(x, y, color.RGBA{uint8(y / side), 0, 0, 255})
		}
	}
	got := Fitted(tall, image.Pt(side, side))
	if first, last := got.RGBAAt(5, 5).R, got.RGBAAt(5, side-5).R; first != 1 || last != 1 {
		t.Errorf("kept fifths %d to %d", first, last)
	}
}
