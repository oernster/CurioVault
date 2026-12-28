package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/domain"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// Labels of the ways along the timeline and of its key.
const (
	earlierLabel = "Earlier"
	laterLabel   = "Later"
	stepLabel    = "One step is"
	listedLabel  = "listed below"
	oneLabel     = "one moment"
	thisLabel    = "this one"
)

// The timeline's lines, then the list under them.
const (
	lineTall    = 70
	linesTop    = 234
	stepY       = 168
	keyY        = 200
	afterLine   = 8 // free at a line's end, so that its last mark is whole
	markReach   = 20
	listGap     = 8
	wideNames   = 500
	tallNames   = 440
	wideDown    = 3
	tallDown    = 7
	dottedRound = 13
)

// moments are the places of the list under the lines, down each column.
func (p *Painter) moments() (out []image.Rectangle) {
	columns, down := 1, tallDown
	if p.g.Wide() {
		columns, down = 2, wideDown
	}
	top := linesTop + lineTall*len(domain.Categories) + listGap
	tall := (p.sheetEnd() - top) / down
	wide := (p.g.Right - layout.Margin - (columns-1)*columnGap) / columns
	for i := range columns * down {
		out = append(out, screens.Rect(layout.Margin+i/down*(wide+columnGap), top+i%down*tall, wide, tall))
	}
	return out
}

func (p *Painter) sheetEnd() int { return (&sheet{bar: p.g.Reader}).end() }

// MomentRows is how many moments a page of the timeline lists.
func (p *Painter) MomentRows() int { return len(p.moments()) }

// Timeline draws a page of the timeline (FR-055, FR-056): a line for each category over the
// moments the page lists.
func (p *Painter) Timeline(v application.Timeline, page int) Drawn {
	const (
		countY, markGap = 100, 21
		oneX, someX     = 17, 64
		listedX         = 94
		countRoom       = 90
	)
	s := p.sheet()
	s.Label(application.TimelineTitle, image.Pt(layout.Margin, headY-buttonEdge), s.right/2, headPx, canvas.SansBold, canvas.Start)
	s.Label(v.Count, image.Pt(s.right, countY), s.right/2, sidePx, canvas.Sans, canvas.End)
	s.redMark(s.right-s.WidthOf(v.Count, sidePx, canvas.Sans)-markGap-markWide, countY+buttonEdge)
	names := tallNames
	if p.g.Wide() {
		names = wideNames
	}
	line := atlas.Dated{StepY: stepY, Box: image.Rect(layout.Margin+names, linesTop, s.right-afterLine, linesTop+lineTall*len(v.Lines))}
	s.Label(stepLabel, image.Pt(layout.Margin, stepY), names, smallPx, canvas.Sans, canvas.Start)
	s.DotKey(image.Pt(layout.Margin+oneX, keyY), image.Pt(layout.Margin+someX, keyY))
	s.Label(listedLabel, image.Pt(layout.Margin+listedX, keyY+screens.LabelDrop(smallPx)), names-listedX, smallPx, canvas.Sans, canvas.Start)

	cells := p.moments()
	from, to := screens.OnPage(len(v.Rows), len(cells), page)
	listed := make([][]int, len(v.Lines))
	for _, r := range v.Rows[from:to] {
		listed[r.Line] = append(listed[r.Line], r.Year)
	}
	s.Paced(line, application.Pace)
	for i, l := range v.Lines {
		s.category(l, linesTop+i*lineTall, names, line)
		s.Dotted(line, application.Pace, listed[i], linesTop+i*lineTall+lineTall/2)
	}
	s.across(line.Box.Max.Y)
	for i, r := range v.Rows[from:to] {
		s.told(cells[i], r)
		s.tap(cells[i], Tap{Act: ShowMoment, At: from + i})
		if last := i+1 == to-from || cells[i+1].Min.X != cells[i].Min.X; !last {
			s.Fill(screens.Rect(cells[i].Min.X, cells[i].Max.Y, cells[i].Dx(), ruleLine), theme.Line)
		}
	}
	pages := screens.Pages(len(v.Rows), len(cells))
	s.pages(page, pages, earlierLabel, laterLabel)
	b := s.bar
	s.Label(pageOf(page, pages), image.Pt((b.StoryBack.Max.X+b.StoryPrev.Min.X)/2, b.StoryBack.Min.Y+b.StoryBack.Dy()/2+screens.LabelDrop(layout.ReadPx)),
		b.StoryPrev.Min.X-b.StoryBack.Max.X, layout.ReadPx, canvas.Sans, canvas.Middle)
	return s.finish(screens.NoControl, application.EventsCredit)
}

// category draws a category's line: its sign, its name and how many moments it has, then its marks.
// One chosen is white on black.
func (s *sheet) category(l application.TimeLine, y, names int, line atlas.Dated) {
	const (
		signTop, signSide = 11, 48
		nameX, countEnd   = 64, 20
		countPx, countGap = 36, 90
	)
	mid := y + lineTall/2
	ink := theme.Black
	if l.On {
		s.Fill(screens.Rect(layout.Margin, y, names-countEnd/2, lineTall), theme.Black)
		ink = theme.White
	}
	s.across(y)
	categorySign(s.Canvas, l.Key, screens.Rect(layout.Margin, y+signTop, signSide, signSide))
	if s.WidthOf(l.Name, sidePx, canvas.SansBold) > names-nameX-countGap {
		s.Cut = append(s.Cut, l.Name)
	}
	s.Say(l.Name, image.Pt(layout.Margin+nameX, mid+screens.LabelDrop(sidePx)), sidePx, canvas.SansBold, ink, canvas.Start)
	s.Say(fmt.Sprint(len(l.Years)), image.Pt(layout.Margin+names-countEnd, mid+screens.LabelDrop(countPx)), countPx, canvas.Sans, ink, canvas.End)
	s.Marked(line, application.Pace, l.Years, mid, markReach, markWide)
	s.tap(image.Rect(layout.Margin, y, s.right, y+lineTall), Tap{Act: Choose, Title: l.Key})
}

// told draws a moment in the list: its date over its sort, its sign, then its name over what it is.
func (s *sheet) told(r image.Rectangle, t application.Told) {
	const (
		dateRoom           = 268
		signX, signSide    = 286, 88
		signUp             = 44
		wordsX             = 398
		up, down           = 10, 46
		labelPx, leastName = 48, 40
	)
	mid := r.Min.Y + r.Dy()/2
	s.Label(t.Date, image.Pt(r.Min.X, mid-up), dateRoom, sidePx, canvas.Sans, canvas.Start)
	s.Shrunk(t.Sort, image.Pt(r.Min.X, mid+down), dateRoom, canvas.SerifItalic, canvas.Start, sidePx, smallPx)
	categorySign(s.Canvas, t.Category, screens.Rect(r.Min.X+signX, mid-signUp, signSide, signSide))
	room := r.Dx() - wordsX
	s.trimmed(t.Label, image.Pt(r.Min.X+wordsX, mid-up), room, s.Fitting(t.Label, room, canvas.SerifBold, labelPx, leastName), canvas.SerifBold)
	s.trimmed(t.By, image.Pt(r.Min.X+wordsX, mid+down), room, sidePx, canvas.Sans)
}

// Where the parts of a moment's page sit.
const (
	momentTop            = 180 // of its picture
	wordsY               = 250 // its date where nothing is over it
	pictureWide          = 780
	pictureGap           = 50
	pictureTall          = 708
	pictureUnder         = 90
	lowWide, lowTall     = 950, 1480 // the heading of its line of time
	overLow              = 70
	datePx, dateStep     = 72, 84
	calendarPx           = 44
	calendarStep         = 58
	calendarGap          = 16
	saidStep, saidGap    = 66, 6
	sourcePx, sourceStep = 40, 50
)

func (p *Painter) low() int {
	if p.g.Wide() {
		return lowWide
	}
	return lowTall
}

// said is how much height a moment's words take in a room.
func (s *sheet) said(m application.Moment, room int) int {
	tall := dateStep + saidStep*len(s.Broken(m.Sentence, room, layout.ReadPx, canvas.Sans)) + saidGap + sourceStep*len(s.Broken(m.Source, room, sourcePx, canvas.SerifItalic))
	if m.Calendar != "" {
		tall += calendarGap + calendarStep*len(s.Broken(m.Calendar, room, calendarPx, canvas.Sans))
	}
	return tall
}

// MomentPicture is the place of a moment's picture, which is shown whole; empty for one with none.
// A long sentence takes its room from it.
func (p *Painter) MomentPicture(m application.Moment) image.Rectangle {
	size := image.Pt(m.Picture.Width, m.Picture.Height)
	if !m.Picture.Usable() {
		return image.Rectangle{}
	}
	room := image.Pt(pictureWide, p.low()-overLow-momentTop)
	if !p.g.Wide() {
		wide := p.g.Right - layout.Margin
		room = image.Pt(wide, min(pictureTall, p.low()-overLow-momentTop-pictureUnder-p.sheet().said(m, wide)))
	}
	if room.Y <= 0 {
		return image.Rectangle{}
	}
	at := image.Pt(layout.Margin, momentTop)
	return image.Rectangle{Min: at, Max: at.Add(canvas.Inside(size, room))}
}

// Moment draws one moment's page (FR-057 to FR-061): pic is its picture, if it has one. before and
// after are the rows of those next to it, below 0 for none.
func (p *Painter) Moment(m application.Moment, pic Picture, before, after int, note string) Drawn {
	const (
		signTop, signSide = 40, 90
		nameX             = 156
		noteUnder         = 168
		sortGap, sortPx   = 30, 52
		wayGap, wayTall   = 20, 110
		waysDown          = 265
	)
	s := p.sheet()
	categorySign(s.Canvas, m.Category, screens.Rect(layout.Margin, signTop, signSide, signSide))
	s.Shrunk(m.Label, image.Pt(nameX, headY), s.right-nameX, canvas.SerifBold, canvas.Start, headPx, buttonPx)
	if note != "" {
		s.warn(note, image.Pt(nameX, noteUnder-sortGap/2), s.right-nameX, noteDatedPx, canvas.Start)
	}
	x, y := layout.Margin, wordsY
	if space := p.MomentPicture(m); pic.shown() && !space.Empty() {
		picture(s.Canvas, pic, space)
		if p.g.Wide() {
			x = space.Max.X + pictureGap
		} else {
			y = space.Max.Y + pictureUnder
		}
	}
	room := s.right - x
	end := s.Label(m.Date, image.Pt(x, y), room, datePx, canvas.SerifBold, canvas.Start)
	s.Label(m.Sort, image.Pt(end+sortGap, y), s.right-end-sortGap, sortPx, canvas.SerifItalic, canvas.Start)
	y += dateStep
	if m.Calendar != "" {
		y = s.lines(m.Calendar, image.Pt(x, y), room, calendarPx, calendarStep, canvas.Sans) + calendarGap
	}
	y = s.lines(m.Sentence, image.Pt(x, y), room, layout.ReadPx, saidStep, canvas.Sans) + saidGap
	y = s.lines(m.Source, image.Pt(x, y), room, sourcePx, sourceStep, canvas.SerifItalic)
	low := p.low()
	if y-sourceStep > low-overLow {
		s.Cut = append(s.Cut, m.Sentence)
	}
	s.among(m, low)
	ways := []way{{application.ReadLabel, Tap{Act: Open, Title: m.Article}}}
	if m.WayDay != "" {
		ways = append(ways, way{m.WayDay, Tap{Act: ShowDay, Day: m.Day}})
	}
	const abreast = 2
	wide := (s.right - layout.Margin - wayGap) / abreast
	for i, w := range ways {
		s.button(screens.Rect(layout.Margin+i*(wide+wayGap), low+waysDown, wide, wayTall), w.label, buttonPx, false, w.to)
	}
	var b, a way
	if before >= 0 {
		b = way{earlierLabel, Tap{Act: ShowMoment, At: before}}
	}
	if after >= 0 {
		a = way{laterLabel, Tap{Act: ShowMoment, At: after}}
	}
	s.turns(b, a)
	credit := application.MomentCredit
	if pic.Image != nil {
		credit += application.PictureCredit
	}
	return s.finish(screens.NoControl, credit)
}

// among draws the line of every moment with a dot on this one.
func (s *sheet) among(m application.Moment, low int) {
	const (
		lineX               = 260
		markX, keyX, keyUp  = 30, 52, 3
		stepDown            = 70
		boxDown, boxFoot    = 140, 220
		lineDown            = 180
		thisX, thisDown     = 44, 192
		dotX                = 17
		stepRoom, labelRoom = lineX - layout.Margin, lineX - layout.Margin - thisX
	)
	end := s.Label(m.Among, image.Pt(layout.Margin, low), s.right, layout.ReadPx, canvas.SansBold, canvas.Start)
	s.redMark(end+markX, low+ruleLine)
	s.Label(oneLabel, image.Pt(end+keyX, low-keyUp), s.right-end-keyX, smallPx, canvas.Sans, canvas.Start)
	s.Label(stepLabel, image.Pt(layout.Margin, low+stepDown), stepRoom, smallPx, canvas.Sans, canvas.Start)
	line := atlas.Dated{StepY: low + stepDown, Box: image.Rect(lineX, low+boxDown, s.right-afterLine, low+boxFoot)}
	s.Paced(line, application.Pace)
	s.Marked(line, application.Pace, m.Years, low+lineDown, markReach, markWide)
	s.Dotted(line, application.Pace, []int{m.Year}, low+lineDown)
	s.Disc(float64(layout.Margin+dotX), float64(low+lineDown), dottedRound+4, theme.Black)
	s.Disc(float64(layout.Margin+dotX), float64(low+lineDown), dottedRound, theme.Dot)
	s.Label(thisLabel, image.Pt(layout.Margin+thisX, low+thisDown), labelRoom, smallPx, canvas.Sans, canvas.Start)
}
