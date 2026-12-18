package ui

import (
	"bytes"
	"image"
	"testing"

	"stalkerl/internal/game"
)

func TestLootLabelsAndGrayscale(t *testing.T) {
	g := openField()
	p := g.Player.Add(image.Pt(1, 0))
	g.Ground[p] = game.Pack{game.Bandage: 1}
	g.Map[p.Y][p.X+1] = game.Water
	g.Map[p.Y+1][p.X] = game.Water
	g.Flames[p.Y+2][p.X] = 3
	r := New()
	r.ShowLoot = true
	r.Draw(g, false, game.Effect{})
	before := bytes.Clone(r.Pix)
	for range 8 {
		r.Shimmer()
	}
	for _, q := range []image.Point{g.Player, p.Add(image.Pt(0, 1)), p.Add(image.Pt(0, 2))} {
		box := cellRect(q)
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				c := r.RGBAAt(x, y)
				if c.R != c.G || c.G != c.B {
					t.Fatalf("non-highlighted tile %v retained color", q)
				}
			}
		}
	}
	name := false
	for y := p.Y * ch; y < (p.Y+1)*ch; y++ {
		for x := (p.X + 1) * cw; x < (p.X+5)*cw; x++ {
			i := r.PixOffset(x, y)
			if !bytes.Equal(before[i:i+4], r.Pix[i:i+4]) {
				t.Fatal("shimmer painted over a label")
			}
			name = name || r.RGBAAt(x, y) == cyan.color()
		}
	}
	if !name {
		t.Fatal("missing colored name next to visible item")
	}
	r.Draw(g, false, game.Effect{})
	before = bytes.Clone(r.Pix)
	g.Ground[g.Player.Add(image.Pt(8, 0))] = game.Pack{game.Medkit: 1}
	r.Draw(g, false, game.Effect{})
	if !bytes.Equal(before, r.Pix) {
		t.Fatal("unseen loot changed the overlay")
	}
}

func TestLootMarker(t *testing.T) {
	pile := game.Pack{game.Rounds: 8, game.Meat: 1}
	if _, got, _ := lootMarker(pile, ""); got != "9x18mm rounds x8 +1" {
		t.Fatalf("unexpected stack label %q", got)
	}
	if glyph, name, c := lootMarker(game.Pack{game.Medkit: 1}, "Bandit"); glyph != "%" || name != "Medkit" || c != gold {
		t.Fatal("corpse should show its loot in gold")
	}
}

func TestLabelPlacement(t *testing.T) {
	for _, p := range []image.Point{{}, {X: game.Width - 1, Y: game.Height - 1}} {
		box, link := labelBox(p, 95, []image.Rectangle{cellRect(p)})
		if box.Empty() || !box.In(image.Rect(0, 0, side, logY)) || box.Overlaps(cellRect(p)) || !link.Empty() {
			t.Fatalf("bad label at map edge %v", p)
		}
	}
	p := image.Pt(10, 10)
	occupied := []image.Rectangle{cellRect(p), cellRect(image.Pt(9, 10)), cellRect(image.Pt(11, 10))}
	box, link := labelBox(p, 95, occupied)
	if link.Empty() || box.Empty() {
		t.Fatal("crowded row should move the label and draw a connector")
	}
	for _, rect := range occupied {
		if box.Overlaps(rect) || link.Overlaps(rect) {
			t.Fatal("label covered a neighboring highlight")
		}
	}
}

func TestCoverOverlayGraysOtherTiles(t *testing.T) {
	g := openField()
	at := g.Player.Add(image.Pt(1, 0))
	g.Map[at.Y][at.X] = game.Rock
	r := New()
	r.ShowCover = true
	r.Draw(g, false, game.Effect{})
	cover := cellRect(at).Min
	if r.RGBAAt(cover.X, cover.Y) != green.color() {
		t.Fatal("solid cover should retain its green highlight")
	}
	for _, p := range []image.Point{g.Player, g.Player.Add(image.Pt(0, 1))} {
		box := cellRect(p)
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				c := r.RGBAAt(x, y)
				if c.R != c.G || c.G != c.B {
					t.Fatalf("non-cover tile %v retained color", p)
				}
			}
		}
	}
}
