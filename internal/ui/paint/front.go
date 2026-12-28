package paint

import (
	"image"
	"strings"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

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

// FrontPicture is the space of item i's picture of; empty for an item that
// shows none.
func (p *Painter) FrontPicture(i int, of domain.Picture) image.Rectangle {
	switch {
	case i == 0:
		space, _ := p.g.Lead.For(image.Pt(of.Width, of.Height))
		return space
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
	for i, w := range f.Ways {
		p.way(c, p.g.Ways[i], w)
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
		screens.Note(c, note, mid, layout.SubtitleY, room, canvas.Middle)
	}
	c.Text(f.Date, layout.Margin, layout.DateY, layout.ReadPx, false, theme.Black, canvas.Start)
	c.Text(f.Edition, p.g.Right, layout.DateY, layout.ReadPx, false, theme.Black, canvas.End)
	for _, r := range p.g.Masthead {
		rule(c, r)
	}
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

// lead draws the lead (FR-004); with no picture its words take the space.
func (p *Painter) lead(c canvas.Canvas, it application.Item, pic Picture) {
	g := p.g.Lead.Bare
	if pic.shown() {
		var space image.Rectangle
		space, g = p.g.Lead.For(image.Pt(it.Picture.Width, it.Picture.Height))
		picture(c, pic, space)
	}
	categorySign(c, it.Topic.Category, g.Sign)
	last := func(y, step, most int) int { return y + (most-1)*step }
	y := screens.Lines(c, it.Name, g.TitleX, g.TitleY, layout.LeadTitleStep, g.Right-g.TitleX, last(g.TitleY, layout.LeadTitleStep, g.TitleLines), layout.LeadPx, canvas.SerifBold)
	y += layout.ShortDrop - layout.LeadTitleStep
	y = screens.Lines(c, it.Short, g.X, y, layout.LeadShortStep, g.Right-g.X, last(y, layout.LeadShortStep, g.ShortLines), layout.ReadPx, canvas.SerifItalic)
	y += layout.OpeningDrop - layout.LeadShortStep
	screens.Lines(c, it.Opening, g.X, y, layout.LeadStep, g.Right-g.X, g.LastY, layout.ReadPx, canvas.Sans)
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
	y := screens.Lines(c, it.Name, from.X, from.Y, layout.TitleStep, width, from.Y+(titleLines-1)*layout.TitleStep, layout.TitlePx, canvas.SerifBold)
	const shortRise = 2 // the short description's first line sits this much nearer
	y = screens.Lines(c, it.Short, from.X, y-shortRise, layout.ShortStep, width, g.LastY, layout.ReadPx, canvas.Sans)
	if !pic.shown() {
		screens.Lines(c, it.Opening, from.X, y, layout.ShortStep, width, g.LastY, layout.ReadPx, canvas.Sans)
	}
}

// link draws a link on its one line (FR-006): its title, then as much of its
// short description as fits.
func (p *Painter) link(c canvas.Canvas, g layout.Link, it application.Item) {
	const gap = 24
	categorySign(c, it.Topic.Category, g.Sign)
	name := text.FitWords(it.Name, c.StyledFits(p.g.LinksRight-g.X, layout.ReadPx, canvas.SerifBold))
	x := c.StyledText(name, g.X, g.Y, layout.ReadPx, canvas.SerifBold, theme.Black, canvas.Start) + gap
	c.Text(text.FitWords(it.Short, c.Fits(p.g.LinksRight-x, layout.ReadPx, false)), x, g.Y, layout.ReadPx, false, theme.Black, canvas.Start)
}

// way draws a button of the front page: its name over a line of what is behind
// it, cut to fit (FR-054, FR-062).
func (p *Painter) way(c canvas.Canvas, r image.Rectangle, w application.Way) {
	const inside, nameDrop, underDrop, underPx = 28, 54, 98, 34
	c.Panel(r, screens.Radius, buttonEdge, nil, theme.Black)
	x, room := r.Min.X+inside, r.Dx()-inside-inside
	c.Text(w.Label, x, r.Min.Y+nameDrop, layout.ReadPx, true, theme.Black, canvas.Start)
	under := text.FitWords(w.Under, c.Fits(room, underPx, false))
	under = strings.Replace(under, ";…", "…", 1)
	c.Text(under, x, r.Min.Y+underDrop, underPx, false, theme.Black, canvas.Start)
}

// cutAbove is how much of the height cut from a tall picture comes off its
// top, in hundredths. What a picture is of tends to sit above its middle:
// of 11 tall ones compared, a quarter kept the subject of each in view.
const cutAbove = 25

// Fitted is img cut and scaled to size, its place on the front page (FR-039).
func Fitted(img image.Image, size image.Point) *image.RGBA {
	return canvas.FitFrom(img, size, cutAbove)
}
