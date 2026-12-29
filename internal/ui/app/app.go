// Package app is the encyclopaedia's run loop: it draws the front page, the
// lists and the reader in the layout the tablet is held in, answers taps and
// has the next edition fetched beside it.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "CurioVault hit a problem"

// LookEvery is how often the date and a waiting retry are looked at (FR-010,
// FR-017). Waits stand still while the tablet sleeps and it can sleep again
// seconds after waking, so this is short and the times themselves are read
// from the clock.
const LookEvery = 5 * time.Second

// NoteDelay is how long an article or a search may take before the screen
// says it is being fetched, so one already kept opens with no line flashing by.
const NoteDelay = 500 * time.Millisecond

// Painter draws the encyclopaedia's frames in one layout.
type Painter interface {
	screens.Drawer
	Toggles(title string, labels []string, on []bool, note string) *image.RGBA
	Geometry() layout.Geometry
	Message(title, detail string) *image.RGBA

	Front(f application.Front, note string, pics []paint.Picture) *image.RGBA
	FrontPicture(i int, of domain.Picture) image.Rectangle
	FrontBox(i int) image.Rectangle
	NavCells(marked int) []image.Rectangle

	List(l application.List, page int, note string, marked int) *image.RGBA
	ListPages(n int) int
	OnPage(n, page int) (from, to int)

	Lay(v story.View) screens.StoryLayout
	Article(r application.Reading, l screens.StoryLayout, page int, note string, marked bool) *image.RGBA

	Pages
}

// Pages are the frames that carry their own places for a tap, with how much
// each has room for.
type Pages interface {
	Keys() []keys.Key
	FindRows(asks bool) int
	Find(f application.Find, note string) paint.Drawn
	ResultRows() int
	Results(r application.Results, page, pages int, note string) paint.Drawn
	OnDay(v application.OnDay, note string) paint.Drawn
	Month(v application.Month) paint.Drawn
	MomentRows() int
	Timeline(v application.Timeline, page int) paint.Drawn
	MomentPicture(m application.Moment) image.Rectangle
	Moment(m application.Moment, pic paint.Picture, before, after int, note string) paint.Drawn
}

// Painters are the painters for both layouts (FR-020).
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l surface.Layout) Painter {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Deps are the collaborators the composition root hands over. Note is what
// to tell the reader about opening Cabinet.
type Deps struct {
	Cabinet  *application.Cabinet
	Note     string
	Stock    application.Stock
	Composer application.Composer
	Finder   application.Finder
	Now      func() time.Time
	Log      application.Logger
	Painters Painters
	Screen   screens.Screen
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// App runs one session. Only the run loop's goroutine touches it; the work
// beside the loop answers through channels.
type App struct {
	d Deps
	// places are the screens opened over the front page, the one showing
	// last; none is the front page.
	places []place
	// note is said once on the screen showing, until the next tap.
	note string
	front
	// pictures are those at hand; article is the one showing.
	pictures *reader.Loader
	article  reader.Article
	fetching
	errand
	// page is the one showing that carries its own places for a tap; wanted
	// the picture on it. drawnOn is the day it was drawn on.
	page    paint.Drawn
	wanted  reader.Want
	drawnOn domain.Day
	shown   screens.Showing // the page the menu opens over
}

// New builds the run loop.
func New(d Deps) *App {
	return &App{d: d, note: d.Note, pictures: reader.NewLoader(d.readPicture, d.Awake, d.Log), errand: newErrand()}
}

// Run shows the encyclopaedia until ctx ends, the window closes or the menu
// closes it.
func (a *App) Run(ctx context.Context) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	if !a.turnover(ctx) {
		a.fetch(ctx, false)
	}
	a.draw(ctx)
	look := a.d.After(LookEvery)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			a.draw(ctx)
		case <-look:
			look = a.d.After(LookEvery)
			if !a.retry.IsZero() && !a.d.Now().Before(a.retry) {
				a.fetch(ctx, a.due())
			}
			if a.turnover(ctx) || a.newDay() {
				a.draw(ctx)
			}
		case f := <-a.fetched:
			a.tookFetched(ctx, f)
		case b := <-a.pictures.Loaded():
			a.tookPictures(ctx, b)
		case <-a.patience:
			a.patience, a.note = nil, a.says
			a.draw(ctx)
		case o := <-a.done:
			a.tookErrand(ctx, o)
		case p := <-a.d.Screen.Taps():
			if a.tap(ctx, p) {
				return
			}
		}
	}
}

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

// session runs the shared screens on this app's screen.
func (a *App) session() screens.Session {
	return screens.Session{
		Screen: a.d.Screen, Drawer: func() screens.Drawer { return a.painter() },
		After: a.d.After, Guard: a.guard, Log: a.d.Log,
	}
}

// guard runs work, turning a panic into a log line and a screen that says so.
func (a *App) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.fault(fmt.Sprint(p))
		}
	}()
	work()
}

func (a *App) fault(detail string) {
	a.d.Log.Printf("panic: %s", detail)
	a.shown.Show(a.session(), a.painter().Message(InternalFault, detail))
}
