package shot

import (
	"context"
	"fmt"
	"slices"

	"remarkablepro-common/ui/atlas/shots"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

// typed is what is written on the picture of the page that finds.
const typed = "mag"

// found draws the pages that find and that tell what happened, each in both
// layouts, the moment labelled d.Moment with its picture. It answers that
// picture's credit too.
func found(ctx context.Context, d Deps, words application.Composer, fonts func(layout.Geometry) *paint.Painter) (out []shots.Shot, credit string, err error) {
	rows := words.Timeline("").Rows
	at := slices.IndexFunc(rows, func(t application.Told) bool { return t.Label == d.Moment })
	if at < 0 {
		return nil, "", fmt.Errorf("%w: no moment is labelled %q", ErrTitles, d.Moment)
	}
	article := d.Known.Moments[at].Words.Article
	if err := d.Stock.Have(ctx, d.Known.Topic(article)); err != nil {
		return nil, "", fmt.Errorf("the article of %q: %w", d.Moment, err)
	}
	a, err := words.Library.Load(article)
	if err != nil {
		return nil, "", err
	}
	img, err := d.Stock.Pictures.Picture(ctx, a.Main.Link)
	if err != nil {
		return nil, "", fmt.Errorf("the picture of %q: %w", d.Moment, err)
	}
	m := words.Moment(at, held{d.Stock.Pictures})
	for _, l := range []struct {
		name string
		g    layout.Geometry
	}{{"landscape", layout.Landscape}, {"portrait", layout.Portrait}} {
		p := fonts(l.g)
		pic := paint.Picture{Image: paint.Fitted(img, p.MomentPicture(m).Size())}
		for _, s := range []struct {
			what string
			page paint.Drawn
		}{
			{"find", p.Find(words.Find(typed, nil, p.FindRows(true)), "")},
			{"day", p.OnDay(words.OnDay(domain.DayOf(d.Now), d.Now), "")},
			{"timeline", p.Timeline(words.Timeline(""), at/p.MomentRows())},
			{"moment", p.Moment(m, pic, at-1, at+1, "")},
		} {
			out = append(out, shots.Shot{Name: fmt.Sprintf("curiovault-%s-%s.png", s.what, l.name), Image: s.page.Frame})
		}
	}
	return out, credited(d.Moment, a.Main), nil
}

// credited names a picture's author and its licence.
func credited(of string, p domain.Picture) string {
	return fmt.Sprintf("%s: %s, %s, %s", of, p.Name, p.Author, p.Licence)
}

// held are pictures all at hand.
type held struct{ application.Pictures }

func (held) Has(string) bool { return true }
