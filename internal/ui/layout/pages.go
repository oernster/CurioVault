package layout

import (
	"image"

	"remarkablepro-common/domain/surface"

	"curiovault/internal/domain"
)

// Portrait is the front page of the portrait drawing, 1620 by 2160: the lead
// across the page with its words beside its picture, the cards side by side
// under it, then the links and the ways to what happened.
var Portrait = portrait()

func portrait() Geometry {
	const (
		cardsRule  = 1116
		cardTop    = 1134
		cardWidth  = 500
		cardGap    = 20
		cardPic    = 230
		cardTitle  = 1422 // the title's baseline under a picture
		bareTitle  = cardTop + 46
		cardLast   = 1610
		linksRule  = 1632
		linkFirst  = 1692
		linkStep   = 60
		navY       = 2040
		barTop     = 1904
		creditY    = 2144
		tileHeight = 144
		leadTop    = 624
		leadPic    = 750
		leadHeight = 472
		shortLines = 2
		waysTop    = 1896
		wayWidth   = 760
		wayHeight  = 122
		wayStep    = 780
	)
	g := base(surface.Portrait, navY, barTop)
	g.tiles(tileHeight, true)
	g.lead(leadTop, g.Right, leadPic, leadHeight, cardsRule, shortLines)
	for i := range domain.Cards {
		x := Margin + i*(cardWidth+cardGap)
		g.Cards = append(g.Cards, Card{
			Box: image.Rect(x, cardTop, x+cardWidth, linksRule), Picture: rect(x, cardTop, cardWidth, cardPic),
			Text: image.Pt(x, cardTitle), Width: cardWidth,
			Bare: image.Pt(x, bareTitle), BareWidth: cardWidth, LastY: cardLast,
		})
	}
	g.links(linkFirst, linkStep, g.Right)
	g.Ways = []image.Rectangle{rect(Margin, waysTop, wayWidth, wayHeight), rect(Margin+wayStep, waysTop, wayWidth, wayHeight)}
	g.Rules = []Rule{across(cardsRule, Thick, g.Right), across(linksRule, Thick, g.Right)}
	g.CreditY = creditY
	return g
}

// Landscape is the front page of the landscape drawing, 2160 by 1620: the lead at
// the left, its picture whole, the cards one above another at its right, then the
// links beside the ways to what happened.
var Landscape = landscape()

func landscape() Geometry {
	const (
		tileHeight = 84
		leadTop    = 500
		leadRight  = 1270
		leadPic    = 580
		leadHeight = 690
		shortLines = 3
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
		linksRight = 1370
		wayLeft    = 1400
		waysTop    = 1242
		wayWidth   = 720
		wayHeight  = 116
		wayStep    = 126
	)
	g := base(surface.Landscape, navY, barTop)
	g.tiles(tileHeight, false)
	g.lead(leadTop, leadRight, leadPic, leadHeight, columnFoot, shortLines)
	g.Lead.Whole = true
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
	g.links(linkFirst, linkStep, linksRight)
	g.Ways = []image.Rectangle{rect(wayLeft, waysTop, wayWidth, wayHeight), rect(wayLeft, waysTop+wayStep, wayWidth, wayHeight)}
	g.CreditY = creditY
	return g
}
