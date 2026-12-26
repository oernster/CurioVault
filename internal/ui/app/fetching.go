package app

import (
	"context"
	"fmt"
	"time"

	"curiovault/internal/application"
	"curiovault/internal/domain"
)

// fetched is what the fetching beside the loop answers: the next edition or
// why there is none. problem is a panic it stopped on.
type fetched struct {
	next    domain.Prepared
	err     error
	problem string
}

// mostAnswers are given by one fetch: how the next edition went, then a panic
// among the pictures.
const mostAnswers = 2

// fetching is the one fetch under way beside the loop.
type fetching struct {
	// fetched is that fetch's own, so none of one since stopped is heard. It has
	// room for every answer, so the work never waits for a loop that is busy
	// with another screen.
	fetched chan fetched
	stop    context.CancelFunc
	// first is that the fetch gets the next edition before all else, as when
	// it is waited for; byHand that the reader asked for it; stuck that it
	// was waited for and could not be fetched (FR-017).
	first, byHand, stuck bool
	// retry is when to try again after a failure; zero with none.
	retry time.Time
}

// due reports whether the next edition is waited for: its day has come, else
// the reader asked for it.
func (a *App) due() bool { return a.byHand || a.d.Cabinet.Present.Due(a.d.Now()) }

// turnover shows the next edition once it is due and the front page is the
// one showing (FR-010 to FR-012); when it is not kept yet, it has it fetched.
// It reports whether the front page has changed.
func (a *App) turnover(ctx context.Context) bool {
	if a.top() != nil || !a.due() {
		return false
	}
	if a.d.Cabinet.Ready() {
		a.d.Cabinet.Advance(a.d.Now())
		a.byHand, a.stuck = false, false
		a.fetch(ctx, false)
		return true
	}
	if a.first {
		return false
	}
	if !a.retry.IsZero() {
		said := a.stuck
		a.stuck = true
		return !said
	}
	a.fetch(ctx, true)
	return true
}

// fetch starts fetching in place of any fetch under way: the pictures of the
// present edition's articles, the next edition unless it is kept, then the
// pictures of its articles (FR-015). first puts the next edition ahead.
func (a *App) fetch(ctx context.Context, first bool) {
	if a.stop != nil {
		a.stop()
	}
	a.fetched = make(chan fetched, mostAnswers)
	a.first, a.retry = first, time.Time{}
	cab := a.d.Cabinet
	to, stock := a.fetched, a.d.Stock
	present, next, draft, ready := cab.Present, cab.Next, cab.Draft(), cab.Ready()
	ctx, a.stop = context.WithCancel(ctx)
	release := a.d.Awake()
	go func() {
		defer release()
		defer func() {
			if p := recover(); p != nil {
				to <- fetched{problem: fmt.Sprint(p)}
			}
		}()
		if !first {
			stock.Bodies(ctx, present.Topics)
		}
		if !ready {
			var err error
			if next, err = stock.Edition(ctx, draft); err != nil {
				to <- fetched{err: err}
				return
			}
			to <- fetched{next: next}
		}
		stock.Bodies(ctx, application.Wanted(present, next))
	}()
}

// tookFetched takes in an answer of the fetch under way.
func (a *App) tookFetched(ctx context.Context, f fetched) {
	switch {
	case f.problem != "":
		a.failed()
		a.fault(f.problem)
	case f.err != nil:
		a.d.Log.Printf("next edition: %v", f.err)
		if a.failed(); a.stuck && a.top() == nil {
			a.draw(ctx)
		}
	default:
		a.first, a.stuck = false, false
		a.d.Cabinet.Prepare(f.next)
		if a.turnover(ctx) {
			a.draw(ctx)
		}
	}
}

// failed has the fetch tried again later. Round leaves only the clock's time,
// which goes on while the tablet sleeps.
func (a *App) failed() {
	a.first, a.stuck = false, a.due()
	a.retry = a.d.Now().Round(0).Add(application.RetryAfter)
}

// foundRandom is the article Random found.
type foundRandom struct {
	run     int
	title   string
	ok      bool
	problem string
}

// random is the search for a random article under way beside the loop, if
// any; patience is when to say so on the screen.
type random struct {
	found     chan foundRandom
	randomRun int
	giveUp    context.CancelFunc
	patience  <-chan time.Time
}

func newRandom() random { return random{found: make(chan foundRandom)} }

// findRandom looks for a random article (FR-031); answering any other
// tap gives the search up.
func (a *App) findRandom(ctx context.Context) {
	run, stock, cab := a.randomRun, a.d.Stock, a.d.Cabinet
	chosen, lists, present := cab.Chosen(), cab.Lists, cab.Present
	ctx, a.giveUp = context.WithCancel(ctx)
	a.patience = a.d.After(NoteDelay)
	release := a.d.Awake()
	go func() {
		defer release()
		f := foundRandom{run: run}
		defer func() {
			if p := recover(); p != nil {
				f.problem = fmt.Sprint(p)
			}
			select {
			case a.found <- f:
			case <-ctx.Done():
			}
		}()
		f.title, f.ok = stock.Random(ctx, chosen, lists, present)
	}()
}

// act clears what was said and gives up the search under way: every tap that
// is answered starts with it.
func (a *App) act() {
	a.note = ""
	a.stopRandom()
}

func (a *App) stopRandom() {
	if a.giveUp != nil {
		a.giveUp()
		a.giveUp = nil
	}
	a.randomRun++
	a.patience = nil
}

// tookRandom opens the article found, else says there is none.
func (a *App) tookRandom(ctx context.Context, f foundRandom) {
	if f.run != a.randomRun {
		return
	}
	a.act()
	switch {
	case f.problem != "":
		a.fault(f.problem)
	case f.ok:
		a.open(ctx, f.title)
	default:
		a.note = application.NoteNoRandom
		a.draw(ctx)
	}
}
