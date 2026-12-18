package ui

import (
	"bytes"
	"image"
	"testing"

	"stalkerl/internal/game"
)

func TestWaterOnlyShimmersOnExposedTiles(t *testing.T) {
	if terrainStyle(game.Reeds) != terrainStyle(game.Grass) {
		t.Fatal("reeds don't match grass")
	}
	r := New()
	g := game.New(42)
	g.Head = game.NVGs // Reach the exposed two-tile margin around the inventory.
	for y := range g.Map {
		for x := range g.Map[y] {
			g.Map[y][x] = game.Water
		}
	}
	g.Map[0][0] = game.Reeds
	g.Enemies = nil
	g.Ground = nil
	g.ToggleExamine()
	g.Look(image.Pt(2, 1))
	r.Draw(g, false, game.Effect{})
	if _, ok := r.water[*g.Cursor]; ok {
		t.Fatal("cursor obscured by water")
	}
	r.DrawInventory(g, 0, Carry)
	before := bytes.Clone(r.Pix)
	var bounds image.Rectangle
	for range 12 {
		bounds = bounds.Union(r.Shimmer())
	}
	changed := false
	window := image.Rect(bagX, bagY, bagRight, bagBottom)
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			offset := r.PixOffset(x, y)
			if bytes.Equal(before[offset:offset+4], r.Pix[offset:offset+4]) {
				continue
			}
			changed = true
			if !image.Pt(x, y).In(bounds) {
				t.Fatalf("shimmer updated pixel outside the upload region at %d, %d", x, y)
			}
			if image.Pt(x, y).In(window) || g.Map.At(image.Pt(x/cw, y/ch)) != game.Water {
				t.Fatalf("shimmer escaped water at %d, %d", x, y)
			}
		}
	}
	if !changed || g.Turn != 1 {
		t.Fatal("shimmer must animate without advancing the turn")
	}
}
