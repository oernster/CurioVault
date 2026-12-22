package application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"remarkablepro-common/application/reading"

	"curiovault/internal/domain"
)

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

// shared is the shared module's stock, which fetches and keeps one article.
func (s Stock) shared() reading.Stock {
	return reading.Stock{Source: s.Source, Library: s.Library, Pictures: s.Pictures, Log: s.Log}
}

// Bodies fetches every picture the topics' articles show, so they can be read
// with the network off (FR-015).
func (s Stock) Bodies(ctx context.Context, topics []domain.Topic) { s.shared().Bodies(ctx, topics) }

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
		if ctx.Err() != nil || errors.Is(err, reading.ErrRefused) {
			return domain.Prepared{}, err
		}
		s.Log.Printf("topic %q: %v", t.Title, err)
		if !errors.Is(err, reading.ErrNoArticle) {
			if failed++; failed == reading.GiveUpAfter {
				return domain.Prepared{}, err
			}
		}
		d = d.Refuse()
	}
	p := d.Prepared()
	for _, t := range p.Edition.Topics[:domain.Pictured] {
		if a, ok := s.shared().Kept(t.Title); ok && a.Main.Usable() && reading.Ended(ctx, s.shared().Keep(ctx, a.Main)) {
			break
		}
	}
	return p, ctx.Err()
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
		err := s.shared().Fetch(ctx, t)
		if err == nil {
			return t.Title, true
		}
		s.Log.Printf("random article %q: %v", t.Title, err)
	}
	return "", false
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
