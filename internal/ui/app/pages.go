package app

import (
	"context"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/domain/letters"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

// dated are the kinds of place that show what happened, by today's date.
var dated = []kind{day, month}

// carries reports whether a place of the kind has a page that carries its own
// places for a tap.
func (k kind) carries() bool { return k >= find }

// marked is the control along the foot that stands for a place of the kind.
func (k kind) marked() int {
	if k == find || k == results {
		return layout.NavFind
	}
	return screens.NoControl
}

// drawPage draws a page that carries its own places for a tap.
func (a *App) drawPage(ctx context.Context, p Painter, pl *place) *image.RGBA {
	c, now := a.d.Composer, a.d.Now()
	if pl.kind != moment {
		a.pictures.Load(ctx, a.wants)
	}
	switch pl.kind {
	case find:
		a.page = p.Find(c.Find(pl.typed, a.d.Cabinet.History, p.FindRows(strings.TrimSpace(pl.typed) != "")), a.note)
	case results:
		per := p.ResultRows()
		a.page = p.Results(c.Results(pl.search), pl.at/per, pl.search.Pages(per), a.note)
	case day:
		a.page = p.OnDay(c.OnDay(pl.day, now), a.note)
	case month:
		a.page = p.Month(c.Month(pl.month, now))
	case timeline:
		a.page = p.Timeline(c.Timeline(pl.only), pl.at/p.MomentRows())
	case moment:
		a.page = a.drawMoment(ctx, p, pl)
	}
	return a.page.Frame
}

// drawMoment draws the moment in row at of those the timeline lists, its
// picture being read (FR-061).
func (a *App) drawMoment(ctx context.Context, p Painter, pl *place) paint.Drawn {
	rows := a.d.Composer.Timeline(pl.only).Rows
	m := a.d.Composer.Moment(rows[pl.at].Of, a.d.Stock.Pictures)
	var pic paint.Picture
	a.wanted = reader.Want{}
	if space := p.MomentPicture(m); !space.Empty() {
		a.wanted = reader.Want{Link: m.Picture.Link, Size: space.Size()}
		a.pictures.Load(ctx, a.wants, []reader.Want{a.wanted})
		img, tried := a.pictures.At(a.wanted)
		pic = paint.Picture{Image: img, Pending: !tried}
	} else {
		a.pictures.Load(ctx, a.wants)
	}
	after := pl.at + 1
	if after == len(rows) {
		after = -1
	}
	return p.Moment(m, pic, pl.at-1, after, a.note)
}

// tapPage answers a tap on a page that carries its own places.
func (a *App) tapPage(ctx context.Context, p Painter, at image.Point) {
	t, ok := a.page.Hit(at)
	if !ok {
		return
	}
	top := a.top()
	switch t.Act {
	case paint.Back:
		a.back(ctx)
		return
	case paint.Open:
		a.have(ctx, t.Title)
		return
	case paint.AskWiki:
		a.search(ctx)
		return
	case paint.Turn:
		if a.turn(ctx, p, t.At) {
			return
		}
	case paint.Press:
		k := p.Keys()[t.At]
		top.typed = letters.Entered(top.typed, k.Types, k.Does == keys.Delete, application.MostTyped)
	case paint.ShowDay:
		a.showDay(t.Day)
	case paint.Months:
		if top.kind == month {
			top.month = t.Month
		} else {
			a.places = append(a.places, place{kind: month, month: top.day.Month})
		}
	case paint.Choose:
		if top.at = 0; top.only == t.Title {
			t.Title = ""
		}
		top.only = t.Title
	case paint.ShowMoment:
		if top.kind == timeline {
			a.places = append(a.places, place{kind: moment, only: top.only})
		}
		a.top().at = t.At
		a.places[len(a.places)-2].at = t.At // the timeline goes with it
	}
	a.act()
	a.draw(ctx)
}

// back closes the place showing.
func (a *App) back(ctx context.Context) {
	a.places = a.places[:len(a.places)-1]
	a.act()
	a.turnover(ctx)
	a.draw(ctx)
}

// showDay shows a day, today for none: in place of the day showing or of the
// choice of days over it, else over what is showing.
func (a *App) showDay(d domain.Day) {
	if d == (domain.Day{}) {
		d = domain.DayOf(a.d.Now())
	}
	if a.top().kind == month {
		a.places = a.places[:len(a.places)-1]
	}
	if a.top().kind == day {
		a.top().day = d
		return
	}
	a.places = append(a.places, place{kind: day, day: d})
}

// turn goes to a page of the place showing; true when more has to be asked
// for first (FR-047).
func (a *App) turn(ctx context.Context, p Painter, page int) (asks bool) {
	top := a.top()
	if top.kind == timeline {
		top.at = page * p.MomentRows()
		return false
	}
	per := p.ResultRows()
	if top.search.Holds(page, per) {
		top.at = page * per
		return false
	}
	a.ask(ctx, top.search, func(ctx context.Context, s application.Search) {
		if s.Err != nil { // what is in hand stays on the page
			a.say(ctx, application.NoteForSearch(s.Err))
			return
		}
		top := a.top()
		if top.search = s; page*per < len(s.Entries) {
			top.at = page * per
		}
		a.draw(ctx)
	})
	return true
}

// search asks Wikipedia for what is typed, else once more for what it did not
// answer, then shows what came of it.
func (a *App) search(ctx context.Context) {
	top := a.top()
	words := top.typed
	if top.kind == results {
		words = top.search.Words
	}
	a.ask(ctx, application.Search{Words: words}, func(ctx context.Context, s application.Search) {
		if a.top().kind == results {
			a.places = a.places[:len(a.places)-1]
		}
		a.places = append(a.places, place{kind: results, search: s})
		a.draw(ctx)
	})
}

// newDay reports whether the page showing tells of a day that is over
// (FR-068).
func (a *App) newDay() bool {
	top := a.top()
	return a.drawnOn != domain.DayOf(a.d.Now()) && (top == nil || slices.Contains(dated, top.kind))
}
