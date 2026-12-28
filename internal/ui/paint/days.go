package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"curiovault/internal/application"
	"curiovault/internal/ui/layout"
	"curiovault/internal/ui/theme"
)

// pageSaid is the page of a list whose end is not known yet; pageOf that of one whose is.
func pageSaid(page int) string      { return fmt.Sprintf("Page %d", page+1) }
func pageOf(page, pages int) string { return fmt.Sprintf("Page %d of %d", page+1, pages) }

// Sizes of the pages of days.
const (
	yearPx      = 72
	titlePx     = 56
	eventsTop   = 160
	noteY       = 148
	todayWide   = 260
	todayTall   = 100
	todayTop    = 36
	noteDatedPx = smallPx
)

// eventPlace is where an event's parts sit under its rule, in each layout.
type eventPlace struct {
	yearDrop, signX, signTop, signSide, wordsX, titleDrop int
	// least is how tall an event is at least; under the room kept after its words.
	least, under int
}

const (
	sentenceDrop = 70 // from an event's title to its sentence's first line
	sentenceStep = 64
	eventAir     = 50
	mostSpare    = 60 // room shared out between events
)

func (p *Painter) eventPlace() eventPlace {
	if p.g.Wide() {
		return eventPlace{yearDrop: 74, signX: 290, signTop: 24, signSide: 110, wordsX: 460, titleDrop: 66, least: 150, under: eventAir}
	}
	return eventPlace{yearDrop: 88, signX: 260, signTop: 24, signSide: 90, wordsX: layout.Margin, titleDrop: 186, under: eventAir}
}

// tall is how much height an event takes.
func (at eventPlace) tall(s *sheet, e application.Happening) int {
	lines := len(s.Broken(e.Sentence, s.right-at.wordsX, layout.ReadPx, canvas.Sans))
	const over = 4 // from the rule to the first line's top beyond the drops
	return max(at.least, at.titleDrop+over+(lines*sentenceStep)) + at.under
}

// OnDay draws what happened on a day (FR-063, FR-064, FR-067).
func (p *Painter) OnDay(v application.OnDay, note string) Drawn {
	s := p.sheet()
	s.Label(v.Title, image.Pt(layout.Margin, headY), s.right-layout.Margin-todayWide, headPx, canvas.SansBold, canvas.Start)
	if v.Today {
		s.Label(application.TodayLabel, image.Pt(s.right, headY), todayWide, layout.ReadPx, canvas.Sans, canvas.End)
	} else {
		s.button(screens.Rect(s.right-todayWide, todayTop, todayWide, todayTall), application.TodayLabel, buttonPx, false, Tap{Act: ShowDay})
	}
	if note != "" {
		s.warn(note, image.Pt(layout.Margin, noteY), s.right-layout.Margin-todayWide, noteDatedPx, canvas.Start)
	}
	if v.None != "" {
		s.Label(v.None, image.Pt(layout.Margin, eventsTop+layout.LeadStep), s.right-layout.Margin, layout.ReadPx, canvas.Sans, canvas.Start)
	} else {
		s.events(v.Events)
	}
	s.turns(way{v.Before.Short(), Tap{Act: ShowDay, Day: v.Before}}, way{v.After.Short(), Tap{Act: ShowDay, Day: v.After}})
	s.beside(application.AnotherTitle, Tap{Act: Months})
	return s.finish(screens.NoControl, application.EventsCredit)
}

// events draws a day's events one under another, the room left over shared between them.
func (s *sheet) events(of []application.Happening) {
	const (
		few, alone       = 2, 24 // so few stand apart by no more
		tapRoom          = 80
		tapDown, tapNeed = 62, 72
		tapPx            = 44
	)
	at := s.p.eventPlace()
	all, talls := 0, make([]int, len(of))
	for i, e := range of {
		talls[i] = at.tall(s, e)
		all += talls[i]
	}
	spare := alone
	if len(of) > few {
		spare = min(mostSpare, max(0, (s.end()-eventsTop-tapRoom-all)/len(of)))
	}
	if left := s.end() - eventsTop - all; spare*len(of) > left {
		spare = max(0, left/len(of))
	}
	y := eventsTop
	for i, e := range of {
		s.across(y)
		s.Say(e.Year, image.Pt(layout.Margin, y+at.yearDrop), yearPx, canvas.SerifBold, theme.Black, canvas.Start)
		categorySign(s.Canvas, e.Category, screens.Rect(at.signX, y+at.signTop, at.signSide, at.signSide))
		s.Shrunk(e.Article, image.Pt(at.wordsX, y+at.titleDrop), s.right-at.wordsX, canvas.SerifBold, canvas.Start, titlePx, sidePx)
		s.lines(e.Sentence, image.Pt(at.wordsX, y+at.titleDrop+sentenceDrop), s.right-at.wordsX, layout.ReadPx, sentenceStep, canvas.Sans)
		s.tap(image.Rect(layout.Margin, y, s.right, y+talls[i]+spare), Tap{Act: Open, Title: e.Article})
		y += talls[i] + spare
	}
	s.across(y)
	if y > s.end() {
		s.Cut = append(s.Cut, fmt.Sprintf("%d events end %d too low", len(of), y-s.end()))
	}
	if y+tapNeed <= s.end() {
		s.Label(application.TapEvent, image.Pt(layout.Margin, y+tapDown), s.right-layout.Margin, tapPx, canvas.Sans, canvas.Start)
	}
}

// Month draws the page of a month's days (FR-064).
func (p *Painter) Month(v application.Month) Drawn {
	const (
		monthTop, monthWide, monthTall = 170, 340, 110
		nameY                          = 250
		daysTop, gap, tallest          = 320, 16, 220
		wideColumns, tallColumns       = 8, 5
		dayPx, eventsPx                = 72, 36
		dayDrop, eventsDrop            = 6, 62
		blackRoom, blackDrop, blackPx  = 70, 44, 44
	)
	s := p.sheet()
	s.Label(application.AnotherTitle, image.Pt(layout.Margin, headY), s.right/2, headPx, canvas.SansBold, canvas.Start)
	s.Label(v.Count, image.Pt(s.right, headY), s.right/2, layout.ReadPx, canvas.Sans, canvas.End)
	s.button(screens.Rect(layout.Margin, monthTop, monthWide, monthTall), v.Before.String(), buttonPx, false, Tap{Act: Months, Month: v.Before})
	s.button(screens.Rect(s.right-monthWide, monthTop, monthWide, monthTall), v.After.String(), buttonPx, false, Tap{Act: Months, Month: v.After})
	s.Say(v.Name, image.Pt(p.g.Width/2, nameY), yearPx, canvas.SerifBold, theme.Black, canvas.Middle)
	columns := tallColumns
	if p.g.Wide() {
		columns = wideColumns
	}
	const longest = 31
	rows := screens.Pages(longest, columns)
	wide := (s.right - layout.Margin - gap*(columns-1)) / columns
	tall := min(tallest, (s.end()-blackRoom-daysTop-gap*(rows-1))/rows)
	today := false
	for i, d := range v.Days {
		r := screens.Rect(layout.Margin+i%columns*(wide+gap), daysTop+i/columns*(tall+gap), wide, tall)
		ink := theme.Black
		if d.Today {
			today, ink = true, theme.White
			s.Panel(r, screens.Radius, buttonEdge, theme.Black, theme.Black)
		} else {
			s.Panel(r, screens.Radius, buttonEdge, nil, theme.Black)
		}
		mid := image.Pt(r.Min.X+wide/2, r.Min.Y+tall/2)
		s.Say(fmt.Sprint(d.Day.Day), mid.Add(image.Pt(0, dayDrop)), dayPx, canvas.SansBold, ink, canvas.Middle)
		s.Say(d.Events, mid.Add(image.Pt(0, eventsDrop)), eventsPx, canvas.Sans, ink, canvas.Middle)
		s.tap(r, Tap{Act: ShowDay, Day: d.Day})
	}
	if today {
		s.Label(application.BlackToday, image.Pt(layout.Margin, daysTop+rows*(tall+gap)+blackDrop), s.right, blackPx, canvas.Sans, canvas.Start)
	}
	s.turns(way{}, way{})
	return s.finish(screens.NoControl, application.EventsCredit)
}
