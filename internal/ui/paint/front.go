package paint

import (
	"image"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// Picture is what an article's space on the front page holds: Image fitted to
// it, else nothing yet while Pending; neither when there is no picture, whose
// space the words then take (FR-019).
type Picture struct {
	Image   image.Image
	Pending bool
}

func (p Picture) shown() bool { return p.Image != nil || p.Pending }

const pictureEdge = 2

// FrontPicture is the space of item i's picture; empty for an item without
// one.
func (p *Painter) FrontPicture(i int) image.Rectangle {
	switch {
	case i == 0:
		return p.g.Lead.Picture
	case i <= len(p.g.Cards):
		return p.g.Cards[i-1].Picture
	}
	return image.Rectangle{}
}

// FrontBox is where a tap opens item i (FR-022).
func (p *Painter) FrontBox(i int) image.Rectangle {
	switch links := i - 1 - len(p.g.Cards); {
	case i == 0:
		return p.g.Lead.Box
	case links < 0:
		return p.g.Cards[i-1].Box
	default:
		return p.g.Links[links].Box
	}
}

// Front draws the front page (FR-001 to FR-009) with pics, the lead's and the
// cards' pictures. note, when there is one, takes the line under the name.
func (p *Painter) Front(f application.Front, note string, pics []Picture) *image.RGBA {
	c := p.newFrame()
	p.masthead(c, f, note)
	for i, cat := range f.Tiles {
		p.tile(c, cat, p.g.Tile(i, len(f.Tiles)))
	}
	for _, r := range p.g.Rules {
		rule(c, r)
	}
	for i, it := range f.Items {
		var pic Picture
		if i < len(pics) {
			pic = pics[i]
		}
		switch links := i - 1 - len(p.g.Cards); {
		case i == 0:
			p.lead(c, it, pic)
		case links < 0:
			p.card(c, p.g.Cards[i-1], it, pic)
		case links < len(p.g.Links):
			p.link(c, p.g.Links[links], it)
		}
	}
	p.foot(c, layout.NavHome)
	c.Text(application.FrontCredit, layout.Margin, p.g.CreditY, layout.CreditPx, false, theme.Black, canvas.Start)
	return c.Img
}

func (p *Painter) masthead(c canvas.Canvas, f application.Front, note string) {
	const besideEmblem = 5
	mid := p.g.Width / 2
	for x, img := range map[int]image.Image{layout.Margin: p.emblems.Left, p.g.Right - layout.EmblemSide: p.emblems.Right} {
		if img != nil {
			c.Picture(img, image.Rect(x, layout.EmblemTop, x+layout.EmblemSide, layout.EmblemTop+layout.EmblemSide))
		}
	}
	c.StyledText(p.about.Title, mid, layout.NameY, layout.NamePx, canvas.SerifBold, theme.Black, canvas.Middle)
	if note == "" {
		c.StyledText(application.Subtitle, mid, layout.SubtitleY, layout.ReadPx, canvas.SerifItalic, theme.Black, canvas.Middle)
	} else {
		room := p.g.Right - layout.Margin - 2*(layout.EmblemSide+besideEmblem)
		p.note(c, note, mid, layout.SubtitleY, room, canvas.Middle)
	}
	c.Text(f.Date, layout.Margin, layout.DateY, layout.ReadPx, false, theme.Black, canvas.Start)
	c.Text(f.Edition, p.g.Right, layout.DateY, layout.ReadPx, false, theme.Black, canvas.End)
	for _, r := range p.g.Masthead {
		rule(c, r)
	}
}

// note says something in red, in letters with no blended edge, which on the
// panel would wash the red out.
func (p *Painter) note(c canvas.Canvas, note string, x, y, room int, a canvas.Anchor) {
	line := text.FitWords(note, c.Fits(room, layout.ReadPx, true))
	c.SolidText(line, x, y, layout.ReadPx, canvas.SansBold, theme.Note, a)
}

// tile draws a category's tile (FR-002): its sign on its colour with its name
// beside it, else under it.
func (p *Painter) tile(c canvas.Canvas, cat domain.Category, r image.Rectangle) {
	const (
		nameDrop  = 19 // from the middle of a tile to the baseline of a name
		nameStrip = 60 // the height a name under its sign takes
		nameRise  = 14
	)
	c.Panel(r, 0, layout.Thin, nil, theme.Black)
	if p.g.Tiles.NameUnder {
		categorySign(c, cat.Key, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y-nameStrip))
		c.Text(cat.Name, r.Min.X+r.Dx()/2, r.Max.Y-nameRise, layout.ReadPx, false, theme.Black, canvas.Middle)
		return
	}
	side := r.Dy()
	categorySign(c, cat.Key, image.Rect(r.Min.X, r.Min.Y, r.Min.X+side, r.Max.Y))
	c.Text(cat.Name, r.Min.X+side+(r.Dx()-side)/2, r.Min.Y+side/2+nameDrop, layout.ReadPx, true, theme.Black, canvas.Middle)
}

// picture draws pic filling r under a thin edge, else the edge alone.
func picture(c canvas.Canvas, pic Picture, r image.Rectangle) {
	if pic.Image != nil {
		c.Picture(pic.Image, r)
	}
	c.Panel(r, 0, pictureEdge, nil, theme.Black)
}

// lines draws s wrapped to width from the baseline y, no line below last; it
// answers the baseline the next line would take.
func lines(c canvas.Canvas, s string, x, y, step, width, last, px int, st canvas.Style) int {
	if s == "" || y > last {
		return y
	}
	most := (last-y)/step + 1
	fits := c.StyledFits(width, px, st)
	for _, l := range text.WrapWords(text.BreakWords(s, fits), fits, most) {
		c.StyledText(l, x, y, px, st, theme.Black, canvas.Start)
		y += step
	}
	return y
}

// lead draws the lead (FR-004); with no picture its words take the space.
func (p *Painter) lead(c canvas.Canvas, it application.Item, pic Picture) {
	g := p.g.Lead.Bare
	if pic.shown() {
		picture(c, pic, p.g.Lead.Picture)
		g = p.g.Lead.Words
	}
	categorySign(c, it.Topic.Category, g.Sign)
	last := func(y, step, most int) int { return y + (most-1)*step }
	y := lines(c, it.Name, g.TitleX, g.TitleY, layout.LeadTitleStep, g.Right-g.TitleX, last(g.TitleY, layout.LeadTitleStep, g.TitleLines), layout.LeadPx, canvas.SerifBold)
	y += layout.ShortDrop - layout.LeadTitleStep
	y = lines(c, it.Short, g.X, y, layout.LeadShortStep, g.Right-g.X, last(y, layout.LeadShortStep, g.ShortLines), layout.ReadPx, canvas.SerifItalic)
	y += layout.OpeningDrop - layout.LeadShortStep
	lines(c, it.Opening, g.X, y, layout.LeadStep, g.Right-g.X, g.LastY, layout.ReadPx, canvas.Sans)
}

// card draws a card (FR-005): its title in at most two lines, then its short
// description; with no picture its opening follows.
func (p *Painter) card(c canvas.Canvas, g layout.Card, it application.Item, pic Picture) {
	const titleLines = 2
	from, width := g.Bare, g.BareWidth
	if pic.shown() {
		picture(c, pic, g.Picture)
		from, width = g.Text, g.Width
	}
	y := lines(c, it.Name, from.X, from.Y, layout.TitleStep, width, from.Y+(titleLines-1)*layout.TitleStep, layout.TitlePx, canvas.SerifBold)
	const shortRise = 2 // the short description's first line sits this much nearer
	y = lines(c, it.Short, from.X, y-shortRise, layout.ShortStep, width, g.LastY, layout.ReadPx, canvas.Sans)
	if !pic.shown() {
		lines(c, it.Opening, from.X, y, layout.ShortStep, width, g.LastY, layout.ReadPx, canvas.Sans)
	}
}

// link draws a link on its one line (FR-006): its title, then as much of its
// short description as fits.
func (p *Painter) link(c canvas.Canvas, g layout.Link, it application.Item) {
	const gap = 24
	categorySign(c, it.Topic.Category, g.Sign)
	name := text.FitWords(it.Name, c.StyledFits(p.g.Right-g.X, layout.ReadPx, canvas.SerifBold))
	x := c.StyledText(name, g.X, g.Y, layout.ReadPx, canvas.SerifBold, theme.Black, canvas.Start) + gap
	c.Text(text.FitWords(it.Short, c.Fits(p.g.Right-x, layout.ReadPx, false)), x, g.Y, layout.ReadPx, false, theme.Black, canvas.Start)
}

// cutAbove is how much of the height cut from a tall picture comes off its
// top, in hundredths. What a picture is of tends to sit above its middle:
// of 11 tall ones compared, a quarter kept the subject of each in view.
const cutAbove = 25

// Fitted is img cut and scaled to size, its place on the front page (FR-039).
func Fitted(img image.Image, size image.Point) *image.RGBA {
	return canvas.FitFrom(img, size, cutAbove)
}
