package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"remarkablepro-common/application/reading"

	"curiovault/internal/domain"
)

func stockOf(w *web, lib *shelf, pics *album, log *logLines) Stock {
	return Stock{Source: w, Library: lib, Pictures: pics, Shuffle: still, Log: log}
}

// FR-015, FR-016: an edition's words and front pictures are kept, a kept
// article is not fetched again, one with no article gives way.
func TestAnEditionIsFetchedAndKept(t *testing.T) {
	t.Parallel()
	l := lists(10)
	w := &web{errs: map[string]error{"astronomy 1": fmt.Errorf("HTTP 404: %w", reading.ErrNoArticle)}}
	lib, pics, log := newShelf(sample(l["instruments"][0])), newAlbum(), &logLines{}
	pics.errs["https://example.com/astronomy 2.jpg"] = errDown
	p, err := stockOf(w, lib, pics, log).Edition(context.Background(), draft(l))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Edition.Topics) != domain.Slots || p.Edition.Has("astronomy 1") || slices.Contains(w.asked, "instruments 1") {
		t.Errorf("edition %+v after asking for %q", p.Edition, w.asked)
	}
	for _, topic := range p.Edition.Topics {
		if !lib.Has(topic.Title) {
			t.Errorf("%q is not kept", topic.Title)
		}
	}
	if len(pics.asked) != domain.Pictured {
		t.Errorf("asked for the pictures %q", pics.asked)
	}
	log.want(t, "astronomy 1", "astronomy 2.jpg")

	refusing := newAlbum()
	refusing.errs["https://example.com/instruments 1.jpg"] = reading.ErrRefused
	if _, err := stockOf(&web{}, lib, refusing, &logLines{}).Edition(context.Background(), draft(l)); err != nil || len(refusing.asked) != 1 {
		t.Errorf("a refused picture: %v after %q", err, refusing.asked)
	}
}

// Every way an edition cannot be filled ends the attempt, its reason given.
func TestAnEditionThatCannotBeFilled(t *testing.T) {
	t.Parallel()
	down := map[string]error{}
	for _, topics := range lists(10) {
		for _, topic := range topics {
			down[topic.Title] = errDown
		}
	}
	w, log := &web{errs: down}, &logLines{}
	if _, err := stockOf(w, newShelf(), newAlbum(), log).Edition(context.Background(), draft(lists(10))); !errors.Is(err, errDown) || len(w.asked) != reading.GiveUpAfter {
		t.Errorf("with the network down: %v after %d topics", err, len(w.asked))
	}
	log.want(t, "down", "down", "down")

	w = &web{errs: map[string]error{"instruments 1": fmt.Errorf("HTTP 429: %w", reading.ErrRefused)}}
	if _, err := stockOf(w, newShelf(), newAlbum(), &logLines{}).Edition(context.Background(), draft(lists(10))); !errors.Is(err, reading.ErrRefused) || len(w.asked) != 1 {
		t.Errorf("a refusal: %v after %q", err, w.asked)
	}
	few := lists(1)
	delete(few, "instruments")
	if _, err := stockOf(&web{}, newShelf(), newAlbum(), &logLines{}).Edition(context.Background(), draft(few)); !errors.Is(err, ErrTooFew) {
		t.Errorf("with seven topics: %v", err)
	}
	full := newShelf()
	full.saveErr = errDown
	if _, err := stockOf(&web{}, full, newAlbum(), &logLines{}).Edition(context.Background(), draft(lists(10))); !errors.Is(err, errDown) {
		t.Errorf("when nothing can be kept: %v", err)
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	w = &web{errs: down}
	if _, err := stockOf(w, newShelf(), newAlbum(), &logLines{}).Edition(ctx, draft(lists(10))); err == nil || len(w.asked) != 1 {
		t.Errorf("once stopped: %v after %q", err, w.asked)
	}
}

// The pictures inside the articles are fetched once; a refusal, a stop and
// several failures in a row each end it; an article that cannot be read is passed over.
func TestTheBodiesPicturesAreKept(t *testing.T) {
	t.Parallel()
	topics := lists(2)["astronomy"]
	lib, pics, log := newShelf(sample(topics[0]), sample(topics[1])), newAlbum(), &logLines{}
	s := stockOf(&web{}, lib, pics, log)
	s.Bodies(context.Background(), append([]domain.Topic{{Title: "Unkept"}}, topics...))
	s.Bodies(context.Background(), topics)
	if len(pics.asked) != 4 || len(pics.held) != 4 {
		t.Errorf("asked for %q", pics.asked)
	}
	log.want(t, "Unkept")

	refusing := newAlbum()
	refusing.errs["https://example.com/astronomy 1.jpg"] = reading.ErrRefused
	s.Pictures = refusing
	s.Bodies(context.Background(), topics)
	if len(refusing.asked) != 1 {
		t.Errorf("after a refusal asked for %q", refusing.asked)
	}
	down := newAlbum()
	for _, link := range pics.asked {
		down.errs[link] = errDown
	}
	s.Pictures = down
	s.Bodies(context.Background(), topics)
	if len(down.asked) != reading.GiveUpAfter {
		t.Errorf("with the network down asked for %q", down.asked)
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	stopped := newAlbum()
	s.Pictures = stopped
	s.Bodies(ctx, topics)
	if len(stopped.asked) != 1 {
		t.Errorf("once stopped asked for %q", stopped.asked)
	}
}

// FR-031: Random gives an article off the front page, fetched when it is not
// kept; a kept one when it cannot be; none when there is none.
func TestRandomGivesAnotherArticle(t *testing.T) {
	t.Parallel()
	l := lists(3)
	present := domain.Edition{Number: 1, Topics: []domain.Topic{l["instruments"][0]}}
	lib, log := newShelf(), &logLines{}
	s := stockOf(&web{}, lib, newAlbum(), log)
	if got, ok := s.Random(context.Background(), domain.Categories, l, present); !ok || got != "instruments 2" || !lib.Has(got) {
		t.Errorf("random gave %q, %v", got, ok)
	}
	s = stockOf(&web{errs: map[string]error{"instruments 2": errDown}}, newShelf(sample(l["archaeology"][2])), newAlbum(), log)
	if got, ok := s.Random(context.Background(), domain.Categories, l, present); !ok || got != "archaeology 3" {
		t.Errorf("offline random gave %q, %v", got, ok)
	}
	s.Library = newShelf()
	if got, ok := s.Random(context.Background(), domain.Categories, l, present); ok {
		t.Errorf("with nothing kept random gave %q", got)
	}
	log.want(t, "instruments 2", "instruments 2")
	s.Shuffle = func(n int, swap func(i, j int)) { swap(0, n-1) }
	if got, ok := s.Random(context.Background(), domain.Categories, l, present); !ok || got != "extremes 3" {
		t.Errorf("shuffled random gave %q, %v", got, ok)
	}
}

func TestWantedHoldsEachTopicOnce(t *testing.T) {
	t.Parallel()
	l := lists(3)["astronomy"]
	got := Wanted(domain.Edition{Topics: l[:2]}, domain.Prepared{Edition: domain.Edition{Topics: l[1:]}})
	if !slices.Equal(got, l) {
		t.Errorf("wanted %+v", got)
	}
}
