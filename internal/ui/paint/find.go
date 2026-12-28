package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// Labels of the ways from what is found.
const (
	searchLabel = "Search Wikipedia"
	againLabel  = "Try again"
)

// The rows of the pages that find: two columns in landscape, one in portrait.
const (
	rowTall   = 150
	columnGap = 60
)

// grid are the places of rows from top down to foot, across the columns first.
func (p *Painter) grid(top, foot int) (out []image.Rectangle) {
	columns := 1
	if p.g.Wide() {
		columns = 2
	}
	wide := (p.g.Right - layout.Margin - (columns-1)*columnGap) / columns
	for y := top; y+rowTall <= foot; y += rowTall {
		for i := range columns {
			out = append(out, screens.Rect(layout.Margin+i*(wide+columnGap), y, wide, rowTall))
		}
	}
	return out
}

// listed draws rows in their places; each opens its article.
func (s *sheet) listed(rows []application.Row, at []image.Rectangle) {
	for i, r := range rows[:min(len(rows), len(at))] {
		s.p.row(s.Canvas, at[i], r)
		s.tap(at[i], Tap{Act: Open, Title: r.Topic.Title})
	}
}

// Where the parts of the page that finds sit.
const (
	typedTop, typedTall = 140, 110
	typedPx             = 64
	answersTop          = 266
	hintInside          = 70
	beforeY             = 316
	beforeTop           = 336
	keysUp              = 28 // from the foot of the keyboard to the bar
)

func (p *Painter) keysTop() int {
	return p.g.Reader.StoryBack.Min.Y - keysUp - keys.Tall(keys.Letters)
}

// Keys are the keys of the page that finds (FR-041).
func (p *Painter) Keys() []keys.Key {
	return keys.Board(image.Pt(layout.Margin, p.keysTop()), p.g.Right-layout.Margin, keys.Letters)
}

// FindRows is how many rows the page that finds has room for: fewer with nothing
// typed, under their heading.
func (p *Painter) FindRows(asks bool) int { return len(p.findGrid(asks)) }

func (p *Painter) findGrid(asks bool) []image.Rectangle {
	top := beforeTop
	if asks {
		top = answersTop
	}
	return p.grid(top, p.keysTop())
}

// Find draws the page that finds (FR-040 to FR-044), what note says in place of its count.
func (p *Painter) Find(f application.Find, note string) Drawn {
	s := p.sheet()
	head := s.Label(application.FindTitle, image.Pt(layout.Margin, headY), s.right, headPx, canvas.SansBold, canvas.Start)
	side, room := image.Pt(s.right, sideY), s.right-head-columnGap
	if note == "" {
		s.Label(f.Count, side, room, sidePx, canvas.Sans, canvas.End)
	} else {
		s.warn(note, side, room, sidePx, canvas.End)
	}
	box := screens.Rect(layout.Margin, typedTop, s.right-layout.Margin, typedTall)
	keys.Typed(s.Canvas, box, f.Typed, typedPx)
	hint := image.Pt(layout.Margin+hintInside, typedTop+typedTall/2+screens.LabelDrop(layout.ReadPx))
	switch {
	case f.None != "":
		s.lines(f.None, image.Pt(layout.Margin, beforeY+layout.LeadStep), s.right-layout.Margin, layout.ReadPx, layout.LeadStep, canvas.Sans)
	case f.Asks():
		s.listed(f.Rows, p.findGrid(true))
	default:
		s.Label(application.FindHint, hint, box.Dx()-hintInside, layout.ReadPx, canvas.Sans, canvas.Start)
		if len(f.Rows) > 0 {
			s.Label(application.FindBefore, image.Pt(layout.Margin, beforeY), box.Dx(), layout.ReadPx, canvas.SansBold, canvas.Start)
		}
		s.listed(f.Rows, p.findGrid(false))
	}
	board := p.Keys()
	keys.Draw(s.Canvas, board)
	for i, k := range board {
		s.tap(k.Box, Tap{Act: Press, At: i})
	}
	s.turns(way{}, way{})
	if f.Asks() {
		s.beside(searchLabel, Tap{Act: AskWiki})
		s.aside(application.FindKept)
	} else {
		s.aside(application.FindHow)
	}
	return s.finish(layout.NavFind, application.WordsCredit)
}

// Where the parts of a page of results sit.
const (
	underY     = 194
	resultsTop = 236
	saysY      = 300
	hereDown   = 50
	hereRows   = 26
	keySide    = 60
)

// ResultRows is how many results a page has room for.
func (p *Painter) ResultRows() int { return len(p.grid(resultsTop, p.g.Reader.StoryBack.Min.Y)) }

// Results draws a page of what Wikipedia's search came to (FR-046 to FR-050), of so many pages.
func (p *Painter) Results(r application.Results, page, pages int, note string) Drawn {
	s := p.sheet()
	room := s.right - layout.Margin
	s.Label(application.ResultsTitle, image.Pt(layout.Margin, headY), room, headPx, canvas.SansBold, canvas.Start)
	under := image.Pt(layout.Margin, underY)
	switch {
	case note != "":
		s.warn(note, under, room, layout.ReadPx, canvas.Start)
	case r.Failed:
		s.warn(r.Under, under, room, layout.ReadPx, canvas.Start)
	default:
		s.trimmed(r.Under, under, room, layout.ReadPx, canvas.Sans)
	}
	if r.Failed {
		y := s.lines(r.Says, image.Pt(layout.Margin, saysY), room, layout.ReadPx, layout.LeadStep, canvas.Sans)
		if r.Here != "" {
			s.trimmed(r.Here, image.Pt(layout.Margin, y+hereDown), room, layout.ReadPx, canvas.SansBold)
			s.listed(r.Rows, p.grid(y+hereDown+hereRows, s.end()))
		}
		var again way
		if r.Again {
			again = way{againLabel, Tap{Act: AskWiki}}
		}
		s.turns(way{}, again)
		return s.finish(layout.NavFind, application.WordsCredit)
	}
	if len(r.Rows) > 0 {
		wide := s.WidthOf(r.Key, sidePx, canvas.Sans)
		s.Label(r.Key, image.Pt(s.right, headY), room/2, sidePx, canvas.Sans, canvas.End)
		categorySign(s.Canvas, "", screens.Rect(s.right-wide-keySide-keySide/3, headY-keySide*3/4, keySide, keySide))
	}
	at := p.grid(resultsTop, p.g.Reader.StoryBack.Min.Y)
	from, to := screens.OnPage(len(r.Rows), len(at), page)
	s.listed(r.Rows[from:to], at)
	s.pages(page, pages, screens.PrevLabel, screens.NextLabel)
	if len(r.Rows) > 0 {
		b := s.bar
		s.Say(pageSaid(page), image.Pt((b.StoryBack.Max.X+b.StoryPrev.Min.X)/2, b.StoryBack.Min.Y+b.StoryBack.Dy()/2+screens.LabelDrop(layout.ReadPx)), layout.ReadPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	return s.finish(layout.NavFind, application.ResultsCredit)
}
