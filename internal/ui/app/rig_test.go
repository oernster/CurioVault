package app

import (
	"context"
	"fmt"
	"image"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

var (
	morning = time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC)
	geo     = layout.Portrait
)

// lists has n topics a category: "instruments 1" and so on.
func lists(n int) domain.Lists {
	l := domain.Lists{}
	for _, c := range domain.Categories {
		for i := range n {
			l[c.Key] = append(l[c.Key], domain.Topic{Title: fmt.Sprintf("%s %d", c.Key, i+1), Category: c.Key})
		}
	}
	return l
}

func unshuffled(int, func(i, j int)) {}

// rig is an app and the world it runs in.
type rig struct {
	t      *testing.T
	screen *testkit.Screen
	lib    *testkit.Library
	web    *testkit.Web
	store  *store
	holds  testkit.Holds
	log    *testkit.Log
	finder *finder
	onPage spotted
	done   chan struct{}

	mu    sync.Mutex
	now   time.Time
	waits map[time.Duration][]chan time.Time
}

// newRig is a tablet never used, its network up.
func newRig(t *testing.T) *rig {
	return &rig{t: t, screen: testkit.NewScreen(surface.Portrait), lib: testkit.NewLibrary(),
		web: testkit.NewWeb(), store: &store{}, log: &testkit.Log{}, finder: &finder{}, done: make(chan struct{}), now: morning,
		waits: map[time.Duration][]chan time.Time{}}
}

func (r *rig) clock() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.now
}

func (r *rig) after(d time.Duration) <-chan time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := make(chan time.Time, 1)
	r.waits[d] = append(r.waits[d], c)
	return c
}

// forget drops the waits of d asked for so far, so that fire waits for one yet
// to come.
func (r *rig) forget(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.waits, d)
}

// fire ends every wait of d the app has asked for, once there is one.
func (r *rig) fire(d time.Duration) {
	r.t.Helper()
	r.eventually("a wait of "+d.String(), func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		asked := r.waits[d]
		for _, c := range asked {
			c <- r.now
		}
		delete(r.waits, d)
		return len(asked) > 0
	})
}

func (r *rig) eventually(what string, holds func() bool) {
	r.t.Helper()
	testkit.Eventually(r.t, what, holds)
}

// start runs the app until the test ends.
func (r *rig) start() {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	painter := func(g layout.Geometry) Painter {
		return drawn{paint.New(g, fonts, screens.About{}, paint.Emblems{}), &r.onPage}
	}
	stock := application.Stock{Source: r.web, Library: r.lib, Pictures: r.web, Shuffle: unshuffled, Log: r.log}
	cab, note := application.Open(r.store, r.store, lists(20), unshuffled, r.log)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(r.done)
		New(Deps{Cabinet: cab, Note: note, Stock: stock,
			Composer: application.Composer{Library: r.lib, Has: func(rune) bool { return true }, Log: r.log, Known: knowing()},
			Finder:   r.finder,
			Now:      r.clock, Log: r.log, Painters: Painters{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
			Screen: r.screen, After: r.after, Awake: r.holds.Hold}).Run(ctx)
	}()
	r.t.Cleanup(func() { cancel(); r.stopped() })
}

func (r *rig) stopped() {
	r.t.Helper()
	testkit.Stopped(r.t, r.done)
}

// sees waits for a frame holding every part, passing over any before it.
func (r *rig) sees(parts ...string) testkit.Shown {
	r.t.Helper()
	return r.screen.Sees(r.t, parts...)
}

func (r *rig) tap(at image.Rectangle) { r.screen.TapIn(at) }

// painter is a real one of the layout the rig starts in.
func (r *rig) painter() *paint.Painter {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	return paint.New(geo, fonts, screens.About{}, paint.Emblems{})
}

// control taps a control along the foot.
func (r *rig) control(i int) { r.tap(r.painter().NavCells(i)[i]) }

// used is a tablet showing its first edition, the next one and every picture
// kept.
func used(t *testing.T) *rig {
	r := newRig(t)
	r.start()
	r.sees("message " + application.FirstTitle)
	r.sees("front Edition 1,", "4 held, 0 pending")
	r.eventually("the next edition's last picture", func() bool { return r.web.Has(testkit.PictureLink("instruments 2" + testkit.LastPicture)) })
	return r
}
