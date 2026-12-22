package layout

import (
	"image"

	"remarkablepro-common/domain/surface"

	"curiovault/internal/domain"
)

// Portrait is the front page of PORTRAIT-MOCKUP.svg, 1620 by 2160: the lead
// across the page with its words beside its picture, the cards side by side
// under it, then the links.
var Portrait = portrait()

func portrait() Geometry {
	const (
		cardsRule  = 1256
		cardTop    = 1274
		cardWidth  = 500
		cardGap    = 20
		cardPic    = 230
		cardTitle  = 1562 // the title's baseline under a picture
		bareTitle  = cardTop + 46
		cardLast   = 1750
		linksRule  = 1772
		linkFirst  = 1832
		linkStep   = 60
		navY       = 2040
		barTop     = 1904
		creditY    = 2144
		tileHeight = 144
		leadTop    = 624
		leadPic    = 750
		leadHeight = 612
	)
	g := base(surface.Portrait, navY, barTop)
	g.tiles(tileHeight, true)
	g.leadBeside(leadTop, leadPic, leadHeight, cardsRule)
	for i := range domain.Cards {
		x := Margin + i*(cardWidth+cardGap)
		g.Cards = append(g.Cards, Card{
			Box: image.Rect(x, cardTop, x+cardWidth, linksRule), Picture: rect(x, cardTop, cardWidth, cardPic),
			Text: image.Pt(x, cardTitle), Width: cardWidth,
			Bare: image.Pt(x, bareTitle), BareWidth: cardWidth, LastY: cardLast,
		})
	}
	g.links(linkFirst, linkStep)
	g.Rules = []Rule{across(cardsRule, Thick, g.Right), across(linksRule, Thick, g.Right)}
	g.CreditY = creditY
	return g
}

// Landscape is the front page of LAYOUT-MOCKUP.svg, 2160 by 1620: the lead at
// the left, the cards one above another at its right, then the links.
var Landscape = landscape()

func landscape() Geometry {
	const (
		tileHeight = 84
		leadTop    = 500
		leadWidth  = 1230
		leadHeight = 364
		column     = 1300 // the cards' left edge
		columnRule = column - 15
		columnFoot = 1210
		slot       = 238 // from one card to the next
		slotGap    = 24
		ruleRise   = 12
		picWidth   = 230
		picGap     = 20
		titleDrop  = 48
		lastDrop   = 206
		linksRule  = 1226
		linkFirst  = 1286
		linkStep   = 62 // the last line's foot stays above the controls' rule
		navY       = 1505
		barTop     = 1370
		creditY    = 1606
	)
	g := base(surface.Landscape, navY, barTop)
	g.tiles(tileHeight, false)
	g.leadUnder(leadTop, leadWidth, leadHeight, columnFoot)
	g.Rules = []Rule{{image.Pt(columnRule, leadTop), image.Pt(columnRule, columnFoot), Thin}, across(linksRule, Thick, g.Right)}
	for i := range domain.Cards {
		y := leadTop + i*slot
		if i > 0 {
			g.Rules = append(g.Rules, Rule{image.Pt(column, y-ruleRise), image.Pt(g.Right, y-ruleRise), Thin})
		}
		text := image.Pt(column, y+titleDrop)
		g.Cards = append(g.Cards, Card{
			Box: rect(column, y, g.Right-column, slot-slotGap), Picture: rect(g.Right-picWidth, y, picWidth, slot-slotGap),
			Text: text, Width: g.Right - picWidth - picGap - column,
			Bare: text, BareWidth: g.Right - column, LastY: y + lastDrop,
		})
	}
	g.links(linkFirst, linkStep)
	g.CreditY = creditY
	return g
}
