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
	g.SetLighting(game.Night)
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
	r.DrawInventory(g, Inventory{Mode: Carry, selected: 0})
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

func TestBlastRippleSpreadsThroughConnectedWater(t *testing.T) {
	r, g := New(), openField()
	center := g.Player.Add(image.Pt(1, 0))
	far := center.Add(image.Pt(3, 0))
	isolated := center.Add(image.Pt(1, 2))
	for x := center.X; x <= far.X; x++ {
		g.Map[center.Y][x] = game.Water
	}
	g.Map[isolated.Y][isolated.X] = game.Water
	blast := game.Effect{Kind: game.Blast, To: center, Area: []game.Point{center}, RippleSources: []game.Point{center}}
	r.Draw(g, false, blast)
	if r.ripples[far] <= r.ripples[center] {
		t.Fatal("wave did not reach connected water beyond the blast")
	}
	if _, ok := r.ripples[isolated]; ok {
		t.Fatal("wave crossed dry ground")
	}
	layer, _ := r.Overlay(blast, Duration(blast), nil)
	if layer.RGBAAt(cellRect(center).Min.X, cellRect(center).Min.Y).A == 0 ||
		layer.RGBAAt(cellRect(far).Min.X, cellRect(far).Min.Y).A != 0 {
		t.Fatal("wave did not start at the blast")
	}
	layer, _ = r.Overlay(blast, Duration(blast)-r.ripples[far]-1, nil)
	if layer.RGBAAt(cellRect(far).Min.X, cellRect(far).Min.Y).A == 0 {
		t.Fatal("wave did not draw along the pool")
	}
	r.hideShimmer(cellRect(far))
	layer, _ = r.Overlay(blast, Duration(blast)-r.ripples[far]-1, nil)
	if layer.RGBAAt(cellRect(far).Min.X, cellRect(far).Min.Y).A != 0 {
		t.Fatal("wave repainted a covered tile")
	}
}
