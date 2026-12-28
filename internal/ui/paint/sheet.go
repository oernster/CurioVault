package paint

import (
	"image"
	"time"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// Act is what a tap on a page that carries its own places asks for.
type Act int

const (
	Back       Act = iota
	Press          // the key at At of the keyboard
	AskWiki        // search for what is typed
	Open           // the article titled Title
	Turn           // to the page At
	ShowDay        // the page of Day
	Months         // the page of days of Month
	Choose         // the category whose key is Title, alone or with all
	ShowMoment     // the moment in row At
)

// Tap is what a place on a page asks for.
type Tap struct {
	Act   Act
	At    int
	Title string
	Day   domain.Day
	Month time.Month
}

// Drawn is a page with the places on it that answer a tap. Cut are the words that had no room.
type Drawn struct {
	Frame *image.RGBA
	Spots []spots.Spot[Tap]
	Cut   []string
}

// Hit is what the tap at a pixel asks for.
func (d Drawn) Hit(at image.Point) (Tap, bool) {
	s, ok := spots.Hit(d.Spots, at, func(Tap) bool { return false })
	return s.Act, ok
}

// The sizes of the words of these pages.
const (
	headPx      = 64
	buttonPx    = layout.ReadPx
	leastButton = 44
	sidePx      = 40
	smallPx     = 34
	headY       = 106
	sideY       = 100
	ruleLine    = 2
	// buttonEdge is the line round a button.
	buttonEdge = 6
)

// sheet is a page being drawn: the shared one with this app's own places.
type sheet struct {
	*atlas.Sheet
	p     *Painter
	taps  []spots.Spot[Tap]
	right int
	bar   screens.Geometry
}

func (p *Painter) sheet() *sheet {
	return &sheet{Sheet: p.dated.Over(p.newFrame().Img), p: p, right: p.g.Right, bar: p.g.Reader}
}

// tap makes r answer.
func (s *sheet) tap(r image.Rectangle, t Tap) {
	s.taps = append(s.taps, spots.Spot[Tap]{Box: r, Act: t})
}

// end is the lowest a page's own words may go.
func (s *sheet) end() int {
	const over = 24
	return s.bar.StoryBack.Min.Y - over
}

// finish draws the foot, with the control at marked in bold, over its credit.
func (s *sheet) finish(marked int, credit string) Drawn {
	s.p.foot(s.Canvas, marked)
	s.Label(credit, image.Pt(layout.Margin, s.p.g.CreditY), s.right-layout.Margin, layout.CreditPx, canvas.Sans, canvas.Start)
	return Drawn{Frame: s.Img, Spots: s.taps, Cut: s.Cut}
}

// button draws a button that asks for t, its label a little smaller where it is
// long; on is white on black.
func (s *sheet) button(r image.Rectangle, label string, px int, on bool, t Tap) {
	const inside = 12
	ink := theme.Black
	if on {
		s.Panel(r, screens.Radius, buttonEdge, theme.Black, theme.Black)
		ink = theme.White
	} else {
		s.Panel(r, screens.Radius, buttonEdge, nil, theme.Black)
	}
	room := r.Dx() - inside - inside
	if px = s.Fitting(label, room, canvas.SansBold, px, leastButton); s.WidthOf(label, px, canvas.SansBold) > room {
		s.Cut = append(s.Cut, label)
	}
	s.Say(label, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px)), px, canvas.SansBold, ink, canvas.Middle)
	s.tap(r, t)
}

// way is a button of the bar that leads on or back; one with no label is not there.
type way struct {
	label string
	to    Tap
}

// turns draws the bar: Back at its left, before and after at its right.
func (s *sheet) turns(before, after way) {
	s.button(s.bar.StoryBack, screens.BackLabel, screens.StoryButtonPx, false, Tap{Act: Back})
	for _, w := range []struct {
		at image.Rectangle
		way
	}{{s.bar.StoryPrev, before}, {s.bar.StoryNext, after}} {
		if w.label != "" {
			s.button(w.at, w.label, screens.StoryButtonPx, false, w.to)
		}
	}
}

// pages is the bar of a page of several, each way named; Page of Pages stands between.
func (s *sheet) pages(page, pages int, before, after string) {
	var b, a way
	if page > 0 {
		b = way{before, Tap{Act: Turn, At: page - 1}}
	}
	if page < pages-1 {
		a = way{after, Tap{Act: Turn, At: page + 1}}
	}
	s.turns(b, a)
}

// beside draws a button in the bar after Back, as wide as its label asks for.
func (s *sheet) beside(label string, t Tap) {
	const gap, inside = 20, 70
	b := s.bar.StoryBack
	r := screens.Rect(b.Max.X+gap, b.Min.Y, s.WidthOf(label, buttonPx, canvas.SansBold)+inside, b.Dy())
	s.button(r, label, buttonPx, false, t)
}

// aside is a line in the bar's right half.
func (s *sheet) aside(words string) {
	const down = 70
	s.Label(words, image.Pt(s.right, s.bar.StoryBack.Min.Y+down), s.right-s.bar.StoryBack.Max.X, sidePx, canvas.Sans, canvas.End)
}

// warn says something once, in the colour of notes.
func (s *sheet) warn(words string, at image.Point, room, px int, a canvas.Anchor) {
	if s.WidthOf(words, px, canvas.SansBold) > room {
		s.Cut = append(s.Cut, words)
	}
	s.SolidText(words, at.X, at.Y, px, canvas.SansBold, theme.Note, a)
}

// lines draws words on as many lines as they take; it answers the next baseline.
func (s *sheet) lines(words string, at image.Point, room, px, step int, st canvas.Style) int {
	for _, l := range s.Broken(words, room, px, st) {
		s.Label(l, at, room, px, st, canvas.Start)
		at.Y += step
	}
	return at.Y
}

// trimmed draws one line that may be cut short, since its whole is told where it leads.
func (s *sheet) trimmed(words string, at image.Point, room, px int, st canvas.Style) {
	s.StyledText(text.FitWords(words, s.StyledFits(room, px, st)), at.X, at.Y, px, st, theme.Black, canvas.Start)
}

// across draws a rule over the page.
func (s *sheet) across(y int) {
	s.Fill(screens.Rect(layout.Margin, y, s.right-layout.Margin, ruleLine), theme.Black)
}

// redMark draws the mark that stands for a moment, its foot on y.
func (s *sheet) redMark(x, y int) {
	s.Fill(screens.Rect(x, y-markHigh, markWide, markHigh), theme.Note)
}

const markWide, markHigh = 7, 40
