package application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"curiovault/internal/domain"
)

// giveUpAfter is how many topics in a row may fail for a reason other than
// having no article before the network is taken to be down.
const giveUpAfter = 3

// ErrTooFew is an edition that ran out of topics to fill it with.
var ErrTooFew = errors.New("too few topics could be fetched")

// Stock fetches articles and pictures and keeps them.
type Stock struct {
	Source   Source
	Library  Library
	Pictures Pictures
	Shuffle  domain.Shuffle
	Log      Logger
}

// Edition fills d with topics whose words are kept, fetching those that are
// not (FR-015), then fetches the front page's pictures. A topic that cannot
// be fetched gives way to the next one (FR-016). A refusal, several failures
// in a row and a tablet that cannot keep the words each end the attempt.
func (s Stock) Edition(ctx context.Context, d domain.Draft) (domain.Prepared, error) {
	failed := 0
	for !d.Full() {
		next, t, ok := d.Propose(s.Shuffle)
		if !ok {
			return domain.Prepared{}, ErrTooFew
		}
		d = next
		if s.Library.Has(t.Title) {
			d = d.Take()
			continue
		}
		a, err := s.Source.Article(ctx, t)
		if err == nil {
			if err := s.Library.Save(a); err != nil {
				return domain.Prepared{}, fmt.Errorf("keeping %q: %w", t.Title, err)
			}
			d, failed = d.Take(), 0
			continue
		}
		if ctx.Err() != nil || errors.Is(err, ErrRefused) {
			return domain.Prepared{}, err
		}
		s.Log.Printf("topic %q: %v", t.Title, err)
		if !errors.Is(err, ErrNoArticle) {
			if failed++; failed == giveUpAfter {
				return domain.Prepared{}, err
			}
		}
		d = d.Refuse()
	}
	p := d.Prepared()
	for _, t := range p.Edition.Topics[:domain.Pictured] {
		if a, ok := s.kept(t.Title); ok && a.Main.Usable() && ended(ctx, s.keep(ctx, a.Main)) {
			break
		}
	}
	return p, ctx.Err()
}

// Bodies fetches every picture the topics' articles show, so they can be read
// with the network off (FR-015). It stops when the source refuses and after
// several failures in a row.
func (s Stock) Bodies(ctx context.Context, topics []domain.Topic) {
	failed := 0
	for _, t := range topics {
		a, ok := s.kept(t.Title)
		if !ok {
			continue
		}
		for _, p := range a.Pictures() {
			err := s.keep(ctx, p)
			if ended(ctx, err) {
				return
			}
			if err == nil {
				failed = 0
				continue
			}
			if failed++; failed == giveUpAfter {
				return
			}
		}
	}
}

// Random is an article of a chosen category that present does not show
// (FR-031): any topic's, fetched when it is not kept; when it cannot be
// fetched, a kept one. ok is false when there is none.
func (s Stock) Random(ctx context.Context, chosen []domain.Category, lists domain.Lists, present domain.Edition) (title string, ok bool) {
	var topics []domain.Topic
	for _, c := range chosen {
		for _, t := range lists[c.Key] {
			if !present.Has(t.Title) {
				topics = append(topics, t)
			}
		}
	}
	s.Shuffle(len(topics), func(i, j int) { topics[i], topics[j] = topics[j], topics[i] })
	for i, t := range topics {
		if s.Library.Has(t.Title) {
			return t.Title, true
		}
		if i > 0 {
			continue
		}
		a, err := s.Source.Article(ctx, t)
		if err == nil {
			err = s.Library.Save(a)
		}
		if err == nil {
			return t.Title, true
		}
		s.Log.Printf("random article %q: %v", t.Title, err)
	}
	return "", false
}

// kept is the kept article titled title; a failure to read it is logged.
func (s Stock) kept(title string) (domain.Article, bool) {
	return load(s.Library, s.Log, title)
}

func load(lib Library, log Logger, title string) (domain.Article, bool) {
	a, err := lib.Load(title)
	if err != nil {
		log.Printf("reading %q: %v", title, err)
		return domain.Article{}, false
	}
	return a, true
}

// keep fetches p unless it is kept, logging a failure.
func (s Stock) keep(ctx context.Context, p domain.Picture) error {
	if s.Pictures.Has(p.Link) {
		return nil
	}
	_, err := s.Pictures.Picture(ctx, p.Link)
	if err != nil && ctx.Err() == nil {
		s.Log.Printf("picture %s: %v", p.Name, err)
	}
	return err
}

// ended reports whether to stop asking after err: the run is over, else the
// source refuses.
func ended(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, ErrRefused)
}

// Wanted are the topics of present and next, each once: whose pictures are
// to be kept.
func Wanted(present domain.Edition, next domain.Prepared) []domain.Topic {
	out := slices.Clone(present.Topics)
	for _, t := range next.Edition.Topics {
		if !present.Has(t.Title) {
			out = append(out, t)
		}
	}
	return out
}
