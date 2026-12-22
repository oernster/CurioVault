package app

import (
	"context"
	"fmt"
	"image"
	"slices"
	"strings"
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
	lib    *library
	web    *web
	store  *store
	log    *logger
	done   chan struct{}

	mu    sync.Mutex
	now   time.Time
	holds int
	waits map[time.Duration][]chan time.Time
}

// newRig is a tablet never used, its network up.
func newRig(t *testing.T) *rig {
	return &rig{t: t, screen: testkit.NewScreen(surface.Portrait), lib: &library{held: map[string]domain.Article{}},
		web: &web{kept: map[string]bool{}}, store: &store{}, log: &logger{}, done: make(chan struct{}), now: morning,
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

// awake counts what holds the tablet awake.
func (r *rig) awake() func() {
	r.held(1)
	return func() { r.held(-1) }
}

func (r *rig) held(by int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.holds += by
	return r.holds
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
	const pause = time.Millisecond
	for deadline := time.Now().Add(testkit.WaitLimit); !holds(); time.Sleep(pause) {
		if time.Now().After(deadline) {
			r.t.Fatalf("never saw %s", what)
		}
	}
}

// start runs the app until the test ends.
func (r *rig) start() {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	painter := func(g layout.Geometry) Painter { return drawn{paint.New(g, fonts, screens.About{}, paint.Emblems{})} }
	stock := application.Stock{Source: r.web, Library: r.lib, Pictures: r.web, Shuffle: unshuffled, Log: r.log}
	cab, note := application.Open(r.store, r.store, lists(20), unshuffled, r.log)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(r.done)
		New(Deps{Cabinet: cab, Note: note, Stock: stock,
			Composer: application.Composer{Library: r.lib, Has: func(rune) bool { return true }, Log: r.log},
			Now:      r.clock, Log: r.log, Painters: Painters{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
			Screen: r.screen, After: r.after, Awake: r.awake}).Run(ctx)
	}()
	r.t.Cleanup(func() { cancel(); r.stopped() })
}

func (r *rig) stopped() {
	r.t.Helper()
	select {
	case <-r.done:
	case <-time.After(testkit.WaitLimit):
		r.t.Fatal("the app did not stop")
	}
}

// sees waits for a frame holding every part, passing over any before it.
func (r *rig) sees(parts ...string) testkit.Shown {
	r.t.Helper()
	const most = 40
	var passed []string
	for range most {
		f := r.screen.Wait(r.t)
		if !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(f.Kind, p) }) {
			return f
		}
		passed = append(passed, f.Kind)
		r.t.Logf("passed %s", f.Kind)
	}
	r.t.Fatalf("no frame holds %q; saw %q", parts, passed)
	return testkit.Shown{}
}

func (r *rig) tap(at image.Rectangle) { r.screen.Tap(at.Min.Add(at.Size().Div(2))) }

// control taps a control along the foot.
func (r *rig) control(i int) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	r.tap(paint.New(geo, fonts, screens.About{}, paint.Emblems{}).NavCells(i)[i])
}

// used is a tablet showing its first edition, the next one and every picture
// kept.
func used(t *testing.T) *rig {
	r := newRig(t)
	r.start()
	r.sees("message " + application.FirstTitle)
	r.sees("front Edition 1,", "4 held, 0 pending")
	r.eventually("the next edition's last picture", func() bool { return r.web.Has("https://example.com/astronomy 6 last.jpg") })
	return r
}
