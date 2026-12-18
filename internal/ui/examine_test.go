package ui

import (
	"bytes"
	"image"
	"testing"

	"golang.org/x/image/math/fixed"

	"stalkerl/internal/game"
)

func TestExamineDetailsStayOppositeCursor(t *testing.T) {
	g := openField()
	g.Player = image.Pt(game.Width/2-1, 18)
	g.ToggleExamine()
	r := New()
	for _, p := range []image.Point{g.Player.Add(image.Pt(-1, 0)), g.Player.Add(image.Pt(1, 0))} {
		*g.Cursor = p
		g.Ground[p] = game.Pack{game.PM: 1}
		r.Draw(g, false, game.Effect{})
		at := cellRect(p).Min
		r.DrawExamineDetails(g)
		box := r.examinePanel
		if box.Empty() || (p.X < game.Width/2 && box.Min.X < mid) ||
			(p.X >= game.Width/2 && box.Max.X > mid) || r.RGBAAt(at.X, at.Y) != cyan.color() {
			t.Fatalf("panel %v covered or displaced the examined cell %v", box, p)
		}
	}
	*g.Cursor = g.Player.Add(image.Pt(game.Sight+1, 0))
	r.Draw(g, false, game.Effect{})
	r.DrawExamineDetails(g)
	before := bytes.Clone(r.Pix)
	g.Ground[*g.Cursor] = game.Pack{game.NVGs: 1}
	r.Draw(g, false, game.Effect{})
	r.DrawExamineDetails(g)
	if !bytes.Equal(before, r.Pix) {
		t.Fatal("examine details revealed an unseen item")
	}
}

func TestWeaponArrowRenders(t *testing.T) {
	r := New()
	for _, size := range []int{14, 18, 20, 22} {
		box, _, _, _, ok := r.faces[size].Glyph(fixed.Point26_6{}, '→')
		if !ok || box.Empty() {
			t.Fatalf("font size %d is missing the weapon arrow", size)
		}
	}
}
