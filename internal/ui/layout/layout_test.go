package layout

import (
	"image"
	"testing"

	"curiovault/internal/domain"
)

var layouts = map[string]Geometry{"landscape": Landscape, "portrait": Portrait}

// FR-002: however many categories are chosen, their tiles fill the block
// from edge to edge, clear of each other and of the lead beneath.
func TestTheTilesFillTheirBlock(t *testing.T) {
	t.Parallel()
	for name, g := range layouts {
		if g.Tiles.Block.Max.Y >= g.Lead.Box.Min.Y {
			t.Errorf("%s: the tiles run into the lead", name)
		}
		for n := 1; n <= len(domain.Categories); n++ {
			rows, all := map[int]image.Rectangle{}, image.Rectangle{}
			for i := range n {
				r := g.Tile(i, n)
				if r.Empty() || !r.In(g.Tiles.Block) {
					t.Errorf("%s: tile %d of %d is at %v", name, i, n, r)
				}
				for j := range i {
					if r.Overlaps(g.Tile(j, n)) {
						t.Errorf("%s: tiles %d and %d of %d overlap", name, j, i, n)
					}
				}
				rows[r.Min.Y] = rows[r.Min.Y].Union(r)
				all = all.Union(r)
			}
			const rounding = tileRows * 2 // a row's width shared out in whole pixels
			for _, row := range rows {
				if g.Tiles.Block.Dx()-row.Dx() > rounding || all.Dy() != g.Tiles.Block.Dy() {
					t.Errorf("%s: of %d tiles a row covers %v of %v", name, n, row, g.Tiles.Block)
				}
			}
		}
	}
}

// No line of a lead lies under what follows it, with a picture and without.
func TestTheLeadsWordsStayInItsBox(t *testing.T) {
	t.Parallel()
	for name, g := range layouts {
		for _, w := range []LeadWords{g.Lead.Words, g.Lead.Bare} {
			if !w.Sign.In(g.Lead.Box) || w.LastY >= g.Lead.Box.Max.Y || w.Right > g.Lead.Box.Max.X {
				t.Errorf("%s: the words %+v leave %v", name, w, g.Lead.Box)
			}
		}
		if g.Lead.Words.Sign.Overlaps(g.Lead.Picture) {
			t.Errorf("%s: the sign is on the picture", name)
		}
	}
}
