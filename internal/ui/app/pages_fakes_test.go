package app

import (
	"context"
	"image"
	"sync"
	"time"

	"remarkablepro-common/domain/passage"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/spots"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/paint"
)

// spotted keeps the places for a tap of the page last drawn.
type spotted struct {
	mu   sync.Mutex
	last []spots.Spot[paint.Tap]
}

func (s *spotted) set(of []spots.Spot[paint.Tap]) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last = of
}

// at is the place that asks for t; empty when there is none.
func (s *spotted) at(t paint.Tap) image.Rectangle {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, one := range s.last {
		if one.Act == t {
			return one.Box
		}
	}
	return image.Rectangle{}
}

// named puts a page's name in place of its drawing, its places kept.
func (p drawn) named(d paint.Drawn, format string, args ...any) paint.Drawn {
	p.onPage.set(d.Spots)
	d.Frame = p.frame(format, args...)
	return d
}

func (p drawn) Find(f application.Find, note string) paint.Drawn {
	return p.named(p.Painter.Find(f, note), "find %q, %d rows, %s: %s", f.Typed, len(f.Rows), f.Count, note)
}

func (p drawn) Results(r application.Results, page, pages int, note string) paint.Drawn {
	return p.named(p.Painter.Results(r, page, pages, note), "results %s, %d rows, %d/%d: %s", r.Under, len(r.Rows), page, pages, note)
}

func (p drawn) OnDay(v application.OnDay, note string) paint.Drawn {
	return p.named(p.Painter.OnDay(v, note), "day %s, today %v, %d events: %s", v.Title, v.Today, len(v.Events), note)
}

func (p drawn) Month(v application.Month) paint.Drawn {
	return p.named(p.Painter.Month(v), "month %s", v.Name)
}

func (p drawn) Timeline(v application.Timeline, page int) paint.Drawn {
	return p.named(p.Painter.Timeline(v, page), "timeline %d, %d rows", page, len(v.Rows))
}

func (p drawn) Moment(m application.Moment, pic paint.Picture, before, after int, note string) paint.Drawn {
	return p.named(p.Painter.Moment(m, pic, before, after, note), "moment %s, picture %v, %d %d: %s", m.Label, pic.Image != nil, before, after, note)
}

// finder answers a search with the pages it has, then with what comes after;
// held keeps it waiting.
type finder struct {
	mu    sync.Mutex
	all   []domain.Entry
	err   error
	held  chan struct{}
	asked []int
}

// each is how many articles one answer brings.
const each = 20

func (f *finder) set(change func(*finder)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

func (f *finder) Find(ctx context.Context, _ string, from int) (application.Found, error) {
	f.mu.Lock()
	held := f.held
	f.mu.Unlock()
	if held != nil {
		select {
		case <-held:
		case <-ctx.Done():
			return application.Found{}, ctx.Err()
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, from)
	if f.err != nil {
		return application.Found{}, f.err
	}
	to := min(from+each, len(f.all))
	out := application.Found{Total: len(f.all), Entries: f.all[from:to]}
	if to < len(f.all) {
		out.Next = to
	}
	return out, nil
}

// momentsHeld is how many moments the rig knows: more than two pages of either
// layout list, those at odd places in the second category.
const momentsHeld = 20

// knowing is what the rig has built in: its subjects, two events and some
// moments, each of a subject.
func knowing() application.Known {
	var subjects []domain.Subject
	for _, some := range lists(20) {
		for _, t := range some {
			subjects = append(subjects, domain.Subject{Topic: t})
		}
	}
	on := func(year int, m time.Month, d int, category, article string) domain.Event {
		return domain.Event{On: domain.Date{Year: year, Month: m, Day: d}, Category: category, Words: passage.Passage{Article: article, Sentences: []string{"Words."}}}
	}
	k := application.Known{Subjects: domain.NewSubjects(subjects), Events: domain.ByDay([]domain.Event{
		on(1964, time.December, 22, "history", "history 9"), on(1900, time.December, 25, "history", "Elsewhere"),
	})}
	for i := range momentsHeld {
		c := domain.Categories[i%2].Key
		e := on(1900+i, time.December, 22, c, c+" 1")
		k.Moments = append(k.Moments, domain.Moment{Event: e, Label: "Moment " + string(rune('A'+i)), Sort: "made"})
	}
	return k
}

// press taps the place that asks for t on the page showing.
func (r *rig) press(t paint.Tap) {
	r.t.Helper()
	at := r.onPage.at(t)
	if at.Empty() {
		r.t.Fatalf("no place asks for %+v", t)
	}
	r.tap(at)
}

// types taps the keys of a word.
func (r *rig) types(word string) {
	r.t.Helper()
	p := r.painter()
	for i, letter := range word {
		for at, k := range p.Keys() {
			if k.Types == string(letter) {
				r.press(paint.Tap{Act: paint.Press, At: at})
			}
		}
		r.sees("find \"" + word[:i+1] + "\"")
	}
}

// drop makes nothing kept but the front page's articles.
func (r *rig) drop() {
	for _, topics := range lists(20) {
		for _, topic := range topics[1:] {
			r.lib.Drop(topic.Title)
		}
	}
}

var errDown = testkit.ErrDown
