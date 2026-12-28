package layout

import (
	"image"

	"remarkablepro-common/ui/canvas"
)

// The steps down a lead's words, from one baseline to the next.
const (
	LeadTitleStep = 74
	LeadShortStep = 60
	ShortDrop     = 66 // from the title's last to the short description's first
	OpeningDrop   = 66 // from the short description's last to the opening's first

	leadSignSide = 66
	leadTitleIn  = 86 // from the sign's left edge to the title
	leadSignRise = 58 // from the title's baseline to the sign's top
)

// leadWords places a lead's words from x to right, the title's first baseline
// at title.
func leadWords(x, right, title, titleLines, shortLines, last int) LeadWords {
	return LeadWords{
		Sign: rect(x, title-leadSignRise, leadSignSide, leadSignSide), X: x, Right: right,
		TitleX: x + leadTitleIn, TitleY: title, TitleLines: titleLines, ShortLines: shortLines, LastY: last,
	}
}

const (
	titleUnderTop = 58 // from the lead's top to its title's first baseline
	leadGap       = 24 // from its picture to its words
)

// lead places a lead from the left margin to right, its picture w by h at the
// left and its words beside it, the short description in at most so many lines.
func (g *Geometry) lead(top, right, w, h, bottom, shortLines int) {
	const titleLines = 3
	title, last := top+titleUnderTop, top+h
	g.Lead = Lead{
		Box: image.Rect(Margin, top, right, bottom), Picture: rect(Margin, top, w, h),
		Words: leadWords(Margin+w+leadGap, right, title, titleLines, shortLines, last),
		Bare:  leadWords(Margin, right, title, titleLines, shortLines, last),
	}
}

// For is the place of a picture of a size and of the words beside it.
func (l Lead) For(size image.Point) (image.Rectangle, LeadWords) {
	size = canvas.Inside(size, l.Picture.Size())
	if !l.Whole || size == (image.Point{}) {
		return l.Picture, l.Words
	}
	picture := image.Rectangle{Min: l.Picture.Min, Max: l.Picture.Min.Add(size)}
	w := l.Words
	return picture, leadWords(picture.Max.X+leadGap, w.Right, w.TitleY, w.TitleLines, w.ShortLines, w.LastY)
}
