package ui

import (
	"bytes"
	"testing"

	"stalkerl/internal/game"
)

func TestFrames(t *testing.T) {
	r := New()
	g := game.New(35)
	r.Draw(g, false, game.Effect{})
	if r.RGBAAt(g.Exit.X*cw, g.Exit.Y*ch) != bg.color() {
		t.Fatal("eastern exit should be hidden outside sight")
	}
	g.Target = &game.Enemy{Pos: g.Player.Add(game.Point{X: 1}), HP: 16}
	g.Enemies = []*game.Enemy{g.Target}
	r.Draw(g, false, game.Effect{})
	turn := g.Begin(game.Fire, game.Point{})
	r.Draw(g, false, turn.Effect)
	for turn.Advance() {
		r.Draw(g, false, turn.Effect)
	}
	g.ToggleExamine()
	g.Cycle()
	r.Draw(g, false, game.Effect{})
	if r.RGBAAt(g.Cursor.X*cw, g.Cursor.Y*ch) != cyan.color() {
		t.Fatal("missing examine cursor")
	}
	r.Draw(g, true, game.Effect{})
	g.ToggleExamine()
	g.HP = 0
	r.Draw(g, false, game.Effect{})
}

func TestGearComparison(t *testing.T) {
	g := game.New(72)
	g.Pack[game.Carbine], g.Pack[game.Vest] = 1, 1
	r := New()
	for _, row := range []int{1, 3} {
		r.DrawInventory(g, Inventory{Mode: Carry, selected: row})
		positive, negative := false, false
		for y := 360; y < 540; y++ {
			for x := bagValue - 48; x < bagValue; x++ {
				c := r.RGBAAt(x, y)
				positive = positive || c == green.color()
				negative = negative || c == red.color()
			}
		}
		if !positive || !negative {
			t.Fatalf("missing green/red comparison on row %d", row)
		}
	}
}

func TestHighlights(t *testing.T) {
	g := game.New(3)
	p := g.Player
	g.Enemies = nil
	g.Ground = map[game.Point]game.Pack{}
	g.Map[p.Y][p.X+1] = game.Crate
	g.Map[p.Y][p.X+2] = game.Rock
	g.Map[p.Y][p.X+3] = game.Grass
	g.Map[p.Y][p.X+4] = game.Wall
	g.Map[p.Y][p.X+5] = game.Crate
	g.Map[p.Y][p.X-1] = game.Grass
	g.Map[p.Y][p.X-2] = game.Grass
	g.Map[p.Y][p.X-3] = game.Grass
	g.Target = &game.Enemy{Pos: game.Point{X: p.X + 3, Y: p.Y}, HP: 16}
	g.Enemies = []*game.Enemy{g.Target}
	for _, dx := range []int{-1, -2, 5} {
		g.Ground[game.Point{X: p.X + dx, Y: p.Y}] = game.Pack{game.Meat: 1}
	}
	g.Corpses[p.Y][p.X-2] = "Rat"
	g.Corpses[p.Y][p.X-3] = "Rat"
	r := New()
	r.Draw(g, false, game.Effect{})
	base := bytes.Clone(r.Pix)
	r.ShowLoot, r.ShowCover = true, true
	r.Draw(g, false, game.Effect{})
	for dx, c := range map[int]ink{-1: cyan, -2: gold, -3: dim, 1: gold, 2: green} {
		if r.RGBAAt((p.X+dx)*cw, p.Y*ch) != c.color() {
			t.Fatalf("wrong highlight at offset %d", dx)
		}
	}
	o := r.PixOffset((p.X+5)*cw, p.Y*ch)
	if !bytes.Equal(r.Pix[o:o+4], base[o:o+4]) {
		t.Fatal("highlight leaked through wall")
	}
	r.ShowLoot, r.ShowCover = false, false
	r.Draw(g, false, game.Effect{})
	if g.Turn != 1 || !bytes.Equal(base, r.Pix) {
		t.Fatal("overlay changed map or spent a turn")
	}
}

func TestLootWindow(t *testing.T) {
	g := game.New(90)
	g.Corpses[g.Player.Y][g.Player.X] = "Bandit"
	g.Ground[g.Player] = game.Pack{game.PM: 1, game.Rounds: 5, game.BanditBadge: 1}
	r := New()
	r.Draw(g, false, game.Effect{})
	r.DrawInventory(g, Inventory{Mode: Loot, selected: 2})
	if r.RGBAAt(mid+18, rowStart+2*rowHeight) != gold.color() {
		t.Fatal("missing loot selection")
	}
	for _, i := range g.Ground[g.Player].List() {
		g.TakeLoot(i)
	}
	r.DrawInventory(g, Inventory{Mode: Loot, selected: 0})
	if g.Turn != 1 || g.Pack[game.BanditBadge] != 1 {
		t.Fatal("loot selection altered score or turn")
	}
}
