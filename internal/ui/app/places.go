package app

import (
	"context"
	"image"
	"slices"
	"time"

	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

// kind is what a place shows.
type kind int

const (
	category kind = iota
	bookmarks
	recent
	article
	// Those from here on carry their own places for a tap.
	find
	results
	day
	month
	timeline
	moment
)

// place is a screen opened over the front page and the page it is on, kept
// while another is open over it (FR-029).
type place struct {
	kind     kind
	category domain.Category
	title    string // an article's topic
	page     int

	// typed is what is written on the page that finds; search what Wikipedia
	// answered; only the category alone on the timeline. at is the first row
	// on the page, else the row a moment is in: a tablet turned keeps it.
	typed  string
	search application.Search
	day    domain.Day
	month  time.Month
	only   string
	at     int
}

// top is the place showing; nil on the front page.
func (a *App) top() *place {
	if len(a.places) == 0 {
		return nil
	}
	return &a.places[len(a.places)-1]
}

// draw shows the place on top in the layout the screen is in.
func (a *App) draw(ctx context.Context) {
	a.guard(func() {
		for a.top() != nil && a.top().kind == article && !a.reads(a.top().title) {
			a.places, a.note = a.places[:len(a.places)-1], application.NoteNoArticle
		}
		p, top := a.painter(), a.top()
		a.drawnOn = domain.DayOf(a.d.Now())
		var frame *image.RGBA
		switch {
		case top != nil && top.kind == article:
			frame = a.drawArticle(ctx, p, top)
		case top != nil && top.kind.carries():
			frame = a.drawPage(ctx, p, top)
		case top != nil:
			a.pictures.Load(ctx, a.wants)
			l, marked := a.list(*top)
			top.page = min(top.page, p.ListPages(len(l.Entries))-1)
			frame = p.List(l, top.page, a.note, marked)
		case a.d.Cabinet.Present.Shown():
			frame = a.drawFront(ctx, p)
		case a.stuck:
			frame = p.Message(application.OfflineTitle, application.OfflineDetail)
		default:
			frame = p.Message(application.FirstTitle, application.FirstDetail)
		}
		a.shown.Show(a.session(), frame)
	})
}

// list is what the list at pl holds and its control along the foot.
func (a *App) list(pl place) (application.List, int) {
	switch pl.kind {
	case bookmarks:
		return a.d.Composer.Bookmarks(a.d.Cabinet.Bookmarks), layout.NavBookmarks
	case recent:
		return a.d.Composer.Recent(a.d.Cabinet.History), layout.NavRecent
	}
	return a.d.Composer.Category(pl.category), screens.NoControl
}

// reads makes title the article at hand; false when it cannot be read.
func (a *App) reads(title string) bool {
	if a.article.Title == title {
		return true
	}
	r, ok := a.d.Composer.Article(title)
	if ok {
		a.article = reader.Article{Title: title, Reading: r}
	}
	return ok
}

// drawArticle draws the page of the article pl is on, its pictures and those
// of the page after it being read (FR-019).
func (a *App) drawArticle(ctx context.Context, p Painter, pl *place) *image.RGBA {
	pl.page = a.article.Turn(ctx, a.pictures, a.wants, p.Shared().Layout, p.Lay, pl.page)
	return p.Article(a.article.Reading, a.article.Laid, pl.page, a.note, a.d.Cabinet.Marked(a.article.Title))
}

// open shows the article titled title over what is showing (FR-022) and puts
// it in the history (FR-034).
func (a *App) open(ctx context.Context, title string) {
	a.act()
	a.article = reader.Article{} // read afresh, so a picture once missing is tried again
	if a.reads(title) {
		a.places = append(a.places, place{kind: article, title: title})
		a.d.Cabinet.Opened(title)
	} else {
		a.note = application.NoteNoArticle
	}
	a.draw(ctx)
}

// tap answers a tap; gone reports that the run is over. A tap on nothing is
// ignored.
func (a *App) tap(ctx context.Context, at image.Point) (gone bool) {
	p := a.painter()
	if screens.MenuHit(p.Geometry().MenuControl, at) {
		return a.menu(ctx)
	}
	if !a.d.Cabinet.Present.Shown() {
		return false
	}
	top := a.top()
	marked := layout.NavHome
	var l application.List
	if top != nil {
		if marked = top.kind.marked(); top.kind < article {
			l, marked = a.list(*top)
		}
	}
	if i := slices.IndexFunc(p.NavCells(marked), func(r image.Rectangle) bool { return screens.MenuHit(r, at) }); i >= 0 {
		a.navigate(ctx, i)
		return false
	}
	switch {
	case top == nil:
		a.tapFront(ctx, p, at)
	case top.kind.carries():
		a.tapPage(ctx, p, at)
	case top.kind == article:
		a.tapPages(ctx, p, at, a.article.Laid.Pages())
		if at.In(p.Geometry().Bookmark) {
			a.act()
			a.note = a.d.Cabinet.Mark(top.title)
			a.draw(ctx)
		}
	default:
		if !a.tapPages(ctx, p, at, p.ListPages(len(l.Entries))) {
			a.tapRow(ctx, p, at, l, top.page)
		}
	}
	return false
}

// tapPages answers the buttons that turn the pages of the place showing and
// go back from it.
func (a *App) tapPages(ctx context.Context, p Painter, at image.Point, pages int) bool {
	g, top := p.Geometry().Reader, a.top()
	switch {
	case at.In(g.StoryBack):
		a.back(ctx)
		return true
	case at.In(g.StoryPrev) && top.page > 0:
		top.page--
	case at.In(g.StoryNext) && top.page < pages-1:
		top.page++
	default:
		return false
	}
	a.act()
	a.draw(ctx)
	return true
}

func (a *App) tapRow(ctx context.Context, p Painter, at image.Point, l application.List, page int) {
	from, to := p.OnPage(len(l.Entries), page)
	for i, e := range l.Entries[from:to] {
		if at.In(p.Geometry().Rows[i]) {
			a.open(ctx, e.Topic.Title)
			return
		}
	}
}

func (a *App) tapFront(ctx context.Context, p Painter, at image.Point) {
	chosen := a.d.Cabinet.Chosen()
	for i, c := range chosen {
		if at.In(p.Geometry().Tile(i, len(chosen))) {
			a.show(ctx, place{kind: category, category: c})
			return
		}
	}
	for i, title := range a.front.titles {
		if at.In(p.FrontBox(i)) {
			a.open(ctx, title)
			return
		}
	}
	for i, r := range p.Geometry().Ways {
		if at.In(r) {
			a.show(ctx, []place{{kind: day, day: domain.DayOf(a.d.Now())}, {kind: timeline}}[i])
			return
		}
	}
}

// show makes pl the one place over the front page.
func (a *App) show(ctx context.Context, pl ...place) {
	a.act()
	a.places = pl
	a.turnover(ctx)
	a.draw(ctx)
}

// navigate answers a control along the foot (FR-008).
func (a *App) navigate(ctx context.Context, control int) {
	switch control {
	case layout.NavHome:
		a.show(ctx)
	case layout.NavRandom:
		a.findRandom(ctx)
	case layout.NavFind:
		a.show(ctx, place{kind: find})
	case layout.NavBookmarks:
		a.show(ctx, place{kind: bookmarks})
	case layout.NavRecent:
		a.show(ctx, place{kind: recent})
	}
}

// menu shows the corner menu and does what was chosen (FR-036).
func (a *App) menu(ctx context.Context) (gone bool) {
	a.act()
	c, _ := a.shown.Over(func() { a.draw(ctx) })(a.session()).MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, nil, nil)
	switch c {
	case screens.Gone:
		return true
	case layout.MenuClose:
		a.d.Log.Printf("closed from the menu")
		return true
	case layout.MenuNewEdition:
		a.places = nil
		a.byHand, a.stuck, a.retry = true, false, time.Time{}
	case layout.MenuCategories:
		if a.chooseCategories(ctx) {
			return true
		}
	}
	a.turnover(ctx)
	a.draw(ctx)
	return false
}

// chooseCategories shows the choice of categories until Back or the timeout
// (FR-037); the next edition is fetched afresh when the choice has changed.
func (a *App) chooseCategories(ctx context.Context) (gone bool) {
	cab := a.d.Cabinet
	before := cab.On()
	note := ""
	for {
		i := a.session().Toggle(ctx, func() screens.Toggler { return a.painter() }, paint.CategoriesTitle, domain.CategoryNames(), cab.On(), note)
		if i == screens.Gone {
			return true
		}
		if i < 0 {
			break
		}
		note = cab.Toggle(i)
	}
	if !slices.Equal(before, cab.On()) {
		a.fetch(ctx, false)
	}
	return false
}
