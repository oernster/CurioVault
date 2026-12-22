package layout

import "image"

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

// How far a lead's title lies under what is above it.
const (
	titleUnderTop     = 58 // the lead's top, where the words have it to themselves
	titleUnderPicture = 78
)

// leadUnder places a lead w wide with its picture, h tall, over its words.
func (g *Geometry) leadUnder(top, w, h, bottom int) {
	const lines = 3 // of the opening
	right, title := Margin+w, top+h+titleUnderPicture
	last := title + ShortDrop + OpeningDrop + (lines-1)*LeadStep
	g.Lead = Lead{
		Box: image.Rect(Margin, top, right, bottom), Picture: rect(Margin, top, w, h),
		Words: leadWords(Margin, right, title, 1, 1, last),
		Bare:  leadWords(Margin, right, top+titleUnderTop, 1, 1, last),
	}
}

// leadBeside places a lead across the page, its picture w by h at the left
// and its words beside it.
func (g *Geometry) leadBeside(top, w, h, bottom int) {
	const (
		gap        = 24
		titleLines = 3
		shortLines = 2
	)
	title, last := top+titleUnderTop, top+h
	g.Lead = Lead{
		Box: image.Rect(Margin, top, g.Right, bottom), Picture: rect(Margin, top, w, h),
		Words: leadWords(Margin+w+gap, g.Right, title, titleLines, shortLines, last),
		Bare:  leadWords(Margin, g.Right, title, titleLines, shortLines, last),
	}
}
