package app

import (
	"context"
	"image"
	"slices"
	"time"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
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
	history
	article
)

// place is a screen opened over the front page and the page it is on, kept
// while another is open over it (FR-029).
type place struct {
	kind     kind
	category domain.Category
	title    string // an article's topic
	page     int
}

// reader is the article showing, laid out for one layout; none when title is
// empty.
type reader struct {
	title   string
	reading application.Reading
	laid    screens.StoryLayout
	laidFor surface.Layout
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
		var frame *image.RGBA
		switch {
		case top != nil && top.kind == article:
			frame = a.drawArticle(ctx, p, top)
		case top != nil:
			a.load(ctx)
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
		a.session().Show(frame)
	})
}

// list is what the list at pl holds and its control along the foot.
func (a *App) list(pl place) (application.List, int) {
	switch pl.kind {
	case bookmarks:
		return a.d.Composer.Bookmarks(a.d.Cabinet.Bookmarks), layout.NavBookmarks
	case history:
		return a.d.Composer.History(a.d.Cabinet.History), layout.NavHistory
	}
	return a.d.Composer.Category(pl.category), paint.NoControl
}

// reads makes title the article at hand; false when it cannot be read.
func (a *App) reads(title string) bool {
	if a.reader.title == title {
		return true
	}
	r, ok := a.d.Composer.Article(title)
	if ok {
		a.reader = reader{title: title, reading: r}
	}
	return ok
}

// drawArticle draws the page of the article pl is on, its pictures and those
// of the page after it being read. A picture that could not be had goes, its
// caption with it, giving its space to the words (FR-019).
func (a *App) drawArticle(ctx context.Context, p Painter, pl *place) *image.RGBA {
	r := &a.reader
	body := r.reading.View.Body
	for i, pic := range r.reading.Pictures {
		if img, tried := a.pics[wholeOf(pic)]; tried && img == nil {
			body[i] = story.Block{}
			delete(r.reading.Pictures, i)
			r.laid = screens.StoryLayout{}
		}
	}
	if l := p.Shared().Layout; r.laid.Pages() == 0 || r.laidFor != l {
		r.laid, r.laidFor = p.Lay(r.reading.View), l
	}
	pl.page = max(0, min(pl.page, r.laid.Pages()-1))
	var groups [2][]want
	for i, pic := range r.reading.Pictures {
		body[i].Picture = nil
		for ahead := range groups {
			if r.laid.Holds(pl.page+ahead, i) {
				w := wholeOf(pic)
				groups[ahead] = append(groups[ahead], w)
				if img := a.pics[w]; img != nil {
					body[i].Picture = img
				}
			}
		}
	}
	a.load(ctx, groups[:]...)
	return p.Article(r.reading, r.laid, pl.page, a.note, a.d.Cabinet.Marked(r.title))
}

// open shows the article titled title over what is showing (FR-022) and puts
// it in the history (FR-034).
func (a *App) open(ctx context.Context, title string) {
	a.act()
	a.reader = reader{} // read afresh, so a picture once missing is tried again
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
		if marked = paint.NoControl; top.kind != article {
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
	case top.kind == article:
		a.tapPages(ctx, p, at, a.laid.Pages())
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
		a.places = a.places[:len(a.places)-1]
		a.act()
		a.turnover(ctx)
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
		a.act()
		a.findRandom(ctx)
	case layout.NavBookmarks:
		a.show(ctx, place{kind: bookmarks})
	case layout.NavHistory:
		a.show(ctx, place{kind: history})
	}
}

// menu shows the corner menu and does what was chosen (FR-036).
func (a *App) menu(ctx context.Context) (gone bool) {
	a.act()
	c, _ := a.session().MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, nil, nil)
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
