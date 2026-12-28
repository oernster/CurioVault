// Package fit draws every page of what is built in, in both layouts. It holds
// each to showing its words whole and to one meaning for every tap.
package fit

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/infrastructure/known"
	"curiovault/internal/infrastructure/topics"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

// fit is a painter in one layout with all that is built in.
type fit struct {
	atlaskit.Fit
	p *paint.Painter
	c application.Composer
	g layout.Geometry
}

const parts = 6

var today = time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC)

// builtIn is all that is built in.
func builtIn(t *testing.T) application.Known {
	t.Helper()
	lists, err := topics.Lists()
	if err != nil {
		t.Fatal(err)
	}
	all, err := known.Load(lists)
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// over runs test in both layouts, each in parts side by side.
func over(t *testing.T, test func(f fit, part int)) {
	t.Helper()
	all := builtIn(t)
	atlaskit.Over(t, parts, func(f atlaskit.Fit, l surface.Layout, part int) {
		g := layout.For(l)
		c := application.Composer{Library: testkit.NewLibrary(), Has: paint.Has(f.Fonts), Log: &testkit.Log{}, Known: all}
		test(fit{f, paint.New(g, f.Fonts, screens.About{}, paint.Emblems{}), c, g}, part)
	})
}

// whole holds a page to its words and its places.
func (f fit) whole(what string, d paint.Drawn) {
	f.Helper()
	for _, words := range d.Cut {
		f.Errorf("%s: no room for %q", what, words)
	}
	foot := image.Rect(0, f.g.NavRule.From.Y, f.g.Width, f.g.Height)
	for i, s := range d.Spots {
		if s.Box.Empty() || !s.Box.In(d.Frame.Rect) || s.Box.Overlaps(foot) {
			f.Errorf("%s: a tap on %+v is at %v", what, s.Act, s.Box)
		}
		for _, o := range d.Spots[:i] {
			if s.Box.Overlaps(o.Box) {
				f.Errorf("%s: %+v and %+v overlap", what, s.Act, o.Act)
			}
		}
	}
}

// FR-063, FR-066: every day of the year shows all its events whole.
func TestEveryDayFits(t *testing.T) {
	over(t, func(f fit, part int) {
		n := 0
		for m := time.January; m <= time.December; m++ {
			if n++; n%parts == part {
				f.whole(m.String(), f.p.Month(f.c.Month(m, today)))
			}
			for d := range domain.Days(m) {
				day := domain.Day{Month: m, Day: d + 1}
				if n++; n%parts == part {
					f.whole(day.String(), f.p.OnDay(f.c.OnDay(day, today), application.NoteNoWiFi))
				}
			}
		}
	})
}

// FR-057, FR-061: every moment shows its words whole, with no picture, a wide
// one and a tall one.
func TestEveryMomentFits(t *testing.T) {
	over(t, func(f fit, part int) {
		for i := range f.c.Known.Moments {
			if i%parts != part {
				continue
			}
			m := f.c.Moment(i, testkit.NewWeb())
			for name, size := range map[string]image.Point{"bare": {}, "wide": image.Pt(960, 540), "tall": image.Pt(480, 960)} {
				m.Picture = domain.Picture{}
				if size != (image.Point{}) {
					m.Picture = domain.Picture{Name: "a", Link: "a", Licence: "CC0", Width: size.X, Height: size.Y}
				}
				pic := paint.Picture{}
				if space := f.p.MomentPicture(m); !space.Empty() {
					pic.Image = image.NewRGBA(image.Rectangle{Max: space.Size()})
				}
				if name != "bare" && pic.Image == nil {
					f.Errorf("%s: no room for its %s picture", m.Label, name)
				}
				f.whole(m.Label+" "+name, f.p.Moment(m, pic, i-1, i+1, ""))
			}
		}
	})
}

// FR-055, FR-056: every page of the timeline, of all and of each category.
func TestTheTimelineFits(t *testing.T) {
	over(t, func(f fit, part int) {
		only := []string{""}
		for _, c := range domain.Categories {
			only = append(only, c.Key)
		}
		n := 0
		for _, key := range only {
			v := f.c.Timeline(key)
			for page := range screens.Pages(len(v.Rows), f.p.MomentRows()) {
				if n++; n%parts == part {
					f.whole(fmt.Sprintf("the timeline %q, page %d", key, page+1), f.p.Timeline(v, page))
				}
			}
		}
	})
}

// FR-041 to FR-050: whatever is typed first, its answer fits, as does each
// thing a search can come to.
func TestFindingFits(t *testing.T) {
	over(t, func(f fit, part int) {
		typed := []string{"", "zzz", strings.Repeat("w", application.MostTyped)}
		for r := 'a'; r <= 'z'; r++ {
			typed = append(typed, string(r))
		}
		for i, words := range typed {
			if i%parts != part {
				continue
			}
			v := f.c.Find(words, nil, f.p.FindRows(words != ""))
			f.whole("typed "+words, f.p.Find(v, ""))
			f.whole("typed and asked "+words, f.p.Find(v, application.NoteSearching))
			s := application.Search{Words: words}
			var some []domain.Entry
			for _, r := range v.Rows {
				some = append(some, r.Entry)
			}
			f.whole("found "+words, f.p.Results(f.c.Results(s.Took(application.Found{Total: 123456, Entries: some, Next: 50}, nil)), 0, 2, ""))
			for _, err := range []error{application.ErrBusy, reading.ErrRefused, testkit.ErrDown} {
				f.whole(words+": "+err.Error(), f.p.Results(f.c.Results(s.Took(application.Found{}, err)), 0, 1, ""))
			}
		}
	})
}

// Every letter of the words built in can be drawn.
func TestEveryLetterCanBeDrawn(t *testing.T) {
	t.Parallel()
	all := builtIn(t)
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	words, err := known.Passages()
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for _, p := range words {
		said = append(said, p.Text(), p.Article)
	}
	for _, s := range all.Subjects.All {
		said = append(said, s.Topic.Title, s.Short)
	}
	for _, m := range all.Moments {
		said = append(said, m.Label, m.Sort)
	}
	for _, s := range said {
		if i := slices.IndexFunc([]rune(s), func(r rune) bool { return !fonts.Has(r, canvas.Sans, canvas.SerifBold, canvas.SerifItalic) }); i >= 0 {
			t.Errorf("no letter for %q in %q", []rune(s)[i], s)
		}
	}
}
