// Package speed times the pages made from what is built in; it holds no checks
// (TESTING.md says how to run it on the tablet).
package speed

import (
	"image"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/infrastructure/known"
	"curiovault/internal/infrastructure/topics"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/paint"
)

var today = time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC)

func builtIn(b *testing.B) application.Known {
	b.Helper()
	lists, err := topics.Lists()
	if err != nil {
		b.Fatal(err)
	}
	all, err := known.Load(lists)
	if err != nil {
		b.Fatal(err)
	}
	return all
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad, for each page.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	c := application.Composer{Library: testkit.NewLibrary(), Has: paint.Has(fonts), Log: &testkit.Log{}, Known: builtIn(b)}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surfaced := make([]byte, qtfb.Bytes(size))
	const middle = 100 // a moment with some on either side of it
	for turn, l := range map[qtfb.Turn]surface.Layout{qtfb.TurnNone: surface.Portrait, qtfb.TurnLeft: surface.Landscape} {
		p := paint.New(layout.For(l), fonts, screens.About{}, paint.Emblems{})
		for name, draw := range map[string]func() paint.Drawn{
			"find":     func() paint.Drawn { return p.Find(c.Find("ma", nil, p.FindRows(true)), "") },
			"day":      func() paint.Drawn { return p.OnDay(c.OnDay(domain.DayOf(today), today), "") },
			"month":    func() paint.Drawn { return p.Month(c.Month(time.December, today)) },
			"timeline": func() paint.Drawn { return p.Timeline(c.Timeline(""), 0) },
			"moment": func() paint.Drawn {
				return p.Moment(c.Moment(middle, testkit.NewWeb()), paint.Picture{}, middle-1, middle+1, "")
			},
		} {
			b.Run(string(l)+"/"+name, func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surfaced, draw().Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// NFR-START-001: what is read before the first page.
func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		builtIn(b)
	}
}
