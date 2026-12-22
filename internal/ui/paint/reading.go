package paint

import (
	"image"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// ListPages is how many pages a list of n entries takes, at least one.
func (p *Painter) ListPages(n int) int {
	per := len(p.g.Rows)
	return max(1, (n+per-1)/per)
}

// OnPage are the places in a list of n entries that page shows, from and up
// to.
func (p *Painter) OnPage(n, page int) (from, to int) {
	per := len(p.g.Rows)
	from = min(page*per, n)
	return from, min(from+per, n)
}

// List draws a page of a list (FR-030, FR-032, FR-034): each entry's sign,
// title and short description, else what the list says when it has none
// (FR-035). marked is the control along the foot the list belongs to.
func (p *Painter) List(l application.List, page int, note string, marked int) *image.RGBA {
	c := p.newFrame()
	c.Text(l.Title, layout.Margin, screens.StoryTitleY, screens.StoryTitlePx, true, theme.Black, canvas.Start)
	if note != "" {
		p.note(c, note, layout.Margin, p.g.UnderY, p.g.Right-layout.Margin, canvas.Start)
	}
	if len(l.Entries) == 0 {
		body := p.g.Reader.StoryBody
		lines(c, l.Empty, body.Min.X, body.Min.Y+layout.ReadPx, layout.LeadStep, body.Dx(), body.Max.Y, layout.ReadPx, canvas.Sans)
	}
	from, to := p.OnPage(len(l.Entries), page)
	for i, e := range l.Entries[from:to] {
		p.row(c, p.g.Rows[i], e)
	}
	p.reader.PageBar(c, page, p.ListPages(len(l.Entries)), screens.BackLabel)
	p.foot(c, marked)
	return c.Img
}

func (p *Painter) row(c canvas.Canvas, r image.Rectangle, e domain.Entry) {
	const (
		signTop   = 24
		signSide  = 90
		wordsX    = 116
		nameDrop  = 62
		shortDrop = 122
	)
	categorySign(c, e.Topic.Category, screens.Rect(r.Min.X, r.Min.Y+signTop, signSide, signSide))
	x := r.Min.X + wordsX
	name := text.FitWords(e.Name, c.StyledFits(r.Max.X-x, layout.ReadPx, canvas.SerifBold))
	c.StyledText(name, x, r.Min.Y+nameDrop, layout.ReadPx, canvas.SerifBold, theme.Black, canvas.Start)
	c.Text(text.FitWords(e.Short, c.Fits(r.Max.X-x, layout.ReadPx, false)), x, r.Min.Y+shortDrop, layout.ReadPx, false, theme.Black, canvas.Start)
	rule(c, layout.Rule{From: image.Pt(r.Min.X, r.Max.Y), To: r.Max, Width: layout.Thin})
}

// Lay splits an article into this layout's pages.
func (p *Painter) Lay(v story.View) screens.StoryLayout { return p.reader.LayStory(v) }

// Article draws a page of an article laid out by Lay (FR-023): its short
// description under its title, else note; marked fills its bookmark (FR-032).
func (p *Painter) Article(r application.Reading, l screens.StoryLayout, page int, note string, marked bool) *image.RGBA {
	img := p.reader.LaidStory(r.View, l, page, screens.BackLabel)
	c := canvas.Over(p.fonts, img)
	y := p.g.UnderY + l.Down()
	room := p.g.Right - layout.Margin
	if note != "" {
		p.note(c, note, layout.Margin, y, room, canvas.Start)
	} else {
		short := text.FitWords(r.Short, c.StyledFits(room, layout.ReadPx, canvas.SerifItalic))
		c.StyledText(short, layout.Margin, y, layout.ReadPx, canvas.SerifItalic, theme.Black, canvas.Start)
	}
	const (
		edge = 6
		span = 80 // units across the button, so the ribbon stands clear of its edge
	)
	b := p.g.Bookmark
	c.Panel(b, screens.Radius, edge, nil, theme.Black)
	bookmark(at(c, b, span), marked)
	p.foot(c, NoControl)
	return img
}
