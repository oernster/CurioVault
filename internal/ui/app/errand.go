package app

import (
	"context"
	"fmt"
	"time"

	"curiovault/internal/application"
	"curiovault/internal/domain"
)

// outcome is what an errand came to: then takes it in on the run loop. problem
// is a panic it stopped on.
type outcome struct {
	run     int
	then    func(ctx context.Context)
	problem string
}

// errand is the one thing the reader waits for that is fetched beside the
// loop, if any; patience is when to say so on the screen, in the words says.
type errand struct {
	done     chan outcome
	run      int
	giveUp   context.CancelFunc
	patience <-chan time.Time
	says     string
}

func newErrand() errand { return errand{done: make(chan outcome)} }

// send has work done beside the loop, saying says when it takes a while;
// answering any other tap gives it up. What work answers is run on the loop.
func (a *App) send(ctx context.Context, says string, work func(ctx context.Context) (then func(ctx context.Context))) {
	a.act()
	run := a.run
	ctx, a.giveUp = context.WithCancel(ctx)
	a.patience, a.says = a.d.After(NoteDelay), says
	release := a.d.Awake()
	go func() {
		defer release()
		o := outcome{run: run}
		defer func() {
			if p := recover(); p != nil {
				o.problem = fmt.Sprint(p)
			}
			select {
			case a.done <- o:
			case <-ctx.Done():
			}
		}()
		o.then = work(ctx)
	}()
}

// act clears what was said and gives up the errand under way: every tap that
// is answered starts with it.
func (a *App) act() {
	a.note = ""
	if a.giveUp != nil {
		a.giveUp()
		a.giveUp = nil
	}
	a.run++
	a.patience = nil
}

// tookErrand takes in what the errand under way came to.
func (a *App) tookErrand(ctx context.Context, o outcome) {
	if o.run != a.run {
		return
	}
	a.act()
	if o.problem != "" {
		a.fault(o.problem)
		return
	}
	o.then(ctx)
}

// say draws the place showing with a line said once.
func (a *App) say(ctx context.Context, note string) {
	a.note = note
	a.draw(ctx)
}

// findRandom looks for a random article (FR-031).
func (a *App) findRandom(ctx context.Context) {
	stock, cab := a.d.Stock, a.d.Cabinet
	chosen, lists, present := cab.Chosen(), cab.Lists, cab.Present
	a.send(ctx, application.NoteFindingMore, func(ctx context.Context) func(context.Context) {
		title, ok := stock.Random(ctx, chosen, lists, present)
		return func(ctx context.Context) {
			if !ok {
				a.say(ctx, application.NoteNoRandom)
				return
			}
			a.open(ctx, title)
		}
	})
}

// have opens the article titled title, fetching it first when it is not kept
// (FR-045, FR-051 to FR-053).
func (a *App) have(ctx context.Context, title string) {
	if a.d.Stock.Library.Has(title) {
		a.open(ctx, title)
		return
	}
	stock, topic := a.d.Stock, a.d.Composer.Known.Topic(title)
	a.send(ctx, application.NoteFindingMore, func(ctx context.Context) func(context.Context) {
		err := stock.Have(ctx, topic)
		return func(ctx context.Context) {
			if err != nil {
				a.d.Log.Printf("article %q: %v", title, err)
				a.say(ctx, application.NoteFor(err))
				return
			}
			a.open(ctx, title)
			a.keep(ctx, topic)
		}
	})
}

// keep has all the pictures of an article fetched beside the loop, so that it
// can be read whole with no connection later on (FR-052).
func (a *App) keep(ctx context.Context, t domain.Topic) {
	stock, log, release := a.d.Stock, a.d.Log, a.d.Awake()
	go func() {
		defer release()
		defer func() {
			if p := recover(); p != nil { // the reader meets the same picture as a fault of its page
				log.Printf("keeping the pictures of %q: panic: %v", t.Title, p)
			}
		}()
		stock.Bodies(ctx, []domain.Topic{t})
	}()
}

// ask searches Wikipedia for what the place showing holds: anew with no search
// in hand, else for more of the same. then takes in what the search has come
// to (FR-046 to FR-050).
func (a *App) ask(ctx context.Context, s application.Search, then func(ctx context.Context, s application.Search)) {
	finder := a.d.Finder
	a.send(ctx, application.NoteSearching, func(ctx context.Context) func(context.Context) {
		found, err := finder.Find(ctx, s.Words, s.Next)
		return func(ctx context.Context) {
			if err != nil {
				a.d.Log.Printf("searching: %v", err)
			}
			then(ctx, s.Took(found, err))
		}
	})
}
