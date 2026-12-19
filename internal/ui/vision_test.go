package ui

import (
	"bytes"
	"image"
	"testing"

	"stalkerl/internal/game"
)

func openField() *game.Game {
	g := game.New(71)
	for y := range g.Map {
		for x := range g.Map[y] {
			g.Map[y][x] = game.Grass
		}
	}
	g.Ground = make(map[game.Point]game.Pack)
	g.Enemies = nil
	return g
}

func TestFogHidesLiveContents(t *testing.T) {
	g := openField()
	r := New()
	r.ShowCover, r.ShowLoot = true, true
	p := g.Player.Add(image.Pt(8, 0))
	g.Cursor = &p
	r.Draw(g, false, game.Effect{})
	before := bytes.Clone(r.Pix)
	g.Exit = p
	g.Map[p.Y][p.X-1] = game.Crate
	g.Ground[p] = game.Pack{game.BanditBadge: 1}
	g.Corpses[p.Y][p.X] = "Bandit"
	g.Enemies = []*game.Enemy{{Pos: p, HP: 16}}
	r.Draw(g, false, game.Effect{})
	if !bytes.Equal(before, r.Pix) {
		t.Fatal("hidden terrain, actor, item or exit leaked through the cursor or overlays")
	}
}

func TestRememberedTerrain(t *testing.T) {
	g := openField()
	r := New()
	r.ShowCover, r.ShowLoot = true, true
	p := g.Player.Add(image.Pt(8, 0))
	g.Map[p.Y][p.X] = game.Water
	g.SetLighting(game.Night)
	g.Head = game.NVGs
	r.Draw(g, false, game.Effect{})
	if _, ok := r.water[p]; !ok {
		t.Fatal("missing visible water")
	}
	g.Head = game.None
	r.Draw(g, false, game.Effect{})
	if !r.Shimmer().Empty() || g.Visible(p) {
		t.Fatal("remembered water still active")
	}
	box := cellRect(p)
	glyph := false
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c := r.RGBAAt(x, y)
			if c.R != c.G || c.G != c.B {
				t.Fatal("remembered terrain should be grayscale")
			}
			glyph = glyph || c != r.RGBAAt(box.Min.X, box.Min.Y)
		}
	}
	if !glyph {
		t.Fatal("missing remembered glyph")
	}
	before := bytes.Clone(r.Pix)
	g.Map[p.Y][p.X] = game.Crate
	g.Ground[p] = game.Pack{game.BanditBadge: 1}
	g.Enemies = []*game.Enemy{{Pos: p, HP: 16}}
	r.Draw(g, false, game.Effect{})
	if !bytes.Equal(before, r.Pix) {
		t.Fatal("changes in the dark altered remembered terrain")
	}
	g.Head = game.NVGs
	r.Draw(g, false, game.Effect{})
	g.Head = game.None
	r.Draw(g, false, game.Effect{})
	if bytes.Equal(before, r.Pix) || r.remembered.At(p) != game.Crate {
		t.Fatal("revisiting did not refresh the terrain under the enemy")
	}
	r.Draw(openField(), false, game.Effect{})
	if r.RGBAAt(box.Min.X, box.Min.Y) != bg.color() {
		t.Fatal("terrain memory leaked into a new run")
	}
}

func TestMuzzleFlashDoesNotRememberTerrain(t *testing.T) {
	g := openField()
	g.SetLighting(game.Night)
	from := g.Player.Add(image.Pt(5, 0))
	g.Enemies = []*game.Enemy{{Pos: from, HP: 16, Kind: "bandit", Weapon: game.PM}}
	turn := g.Begin(game.HoldBreath, game.Point{})
	if !turn.Advance() || turn.Effect.Kind != game.Shot {
		t.Fatal("expected an enemy shot from outside night sight")
	}
	r := New()
	e := turn.Effect
	r.Draw(g, false, e)
	layer, _ := r.Overlay(e, Duration(e), nil)
	for _, p := range e.Muzzle {
		c := cellRect(p).Min
		if layer.RGBAAt(c.X, c.Y).A == 0 || r.RGBAAt(c.X, c.Y) != bg.color() ||
			r.remembered.At(p) != 0 || r.visible[p.Y][p.X] {
			t.Fatalf("expected an overlay only at %v", p)
		}
	}
	turn.Advance()
	r.Draw(g, false, turn.Effect)
	layer, bounds := r.Overlay(turn.Effect, Duration(turn.Effect), nil)
	c := cellRect(from).Min
	if !bounds.Empty() || layer.RGBAAt(c.X, c.Y).A != 0 || r.RGBAAt(c.X, c.Y) != bg.color() {
		t.Fatal("flash persisted after the shot")
	}
}

func TestFixedMapExtent(t *testing.T) {
	g := openField()
	r := New()
	for _, p := range []image.Point{g.Player, {}, {X: game.Width - 1, Y: game.Height - 1}} {
		g.Player = p
		r.Draw(g, false, game.Effect{})
		if r.RGBAAt(p.X*cw, p.Y*ch) != gold.color() {
			t.Fatalf("player not at fixed map position %v", p)
		}
	}
}

func TestDaylightNVGsHideAndRestoreMapMemory(t *testing.T) {
	g, r := openField(), New()
	p := g.Player.Add(image.Pt(1, 0))
	r.Draw(g, false, game.Effect{})
	g.Head = game.NVGs
	r.Draw(g, false, game.Effect{})
	c := cellRect(p).Min
	if r.RGBAAt(c.X, c.Y) != bg.color() || r.remembered.At(p) != game.Grass || r.visible[p.Y][p.X] {
		t.Fatal("daylight NVGs should black out sight while retaining exploration")
	}
	g.Head = game.None
	r.Draw(g, false, game.Effect{})
	if r.RGBAAt(c.X, c.Y) == bg.color() || !r.visible[p.Y][p.X] {
		t.Fatal("removing NVGs should restore the map")
	}
}

func TestLevelTransitionClearsRememberedTerrain(t *testing.T) {
	g, r := game.New(71), New()
	g.Player = g.Exit.Add(image.Pt(-1, 0))
	g.Map[g.Player.Y][g.Player.X] = game.Grass
	r.Draw(g, false, game.Effect{})
	p := g.Player
	if r.remembered.At(p) == 0 {
		t.Fatal("expected visible terrain on the swamp")
	}
	if !g.Act(game.Move, image.Pt(1, 0)) || g.Level() != 2 {
		t.Fatal("failed to enter the bandit camp")
	}
	r.Draw(g, false, game.Effect{})
	if r.remembered.At(p) != 0 {
		t.Fatal("swamp terrain leaked into the camp")
	}
}

func TestIsolatedLight(t *testing.T) {
	g := openField()
	r := New()
	source := g.Player.Add(image.Pt(18, 0))
	g.Flames[source.Y][source.X] = 3
	g.Act(game.HoldBreath, game.Point{})
	r.Draw(g, false, game.Effect{})
	if r.RGBAAt(source.X*cw, source.Y*ch) == bg.color() {
		t.Fatal("distant fire is outside view")
	}
	for _, dx := range []int{6, 10, 13, 23} {
		p := cellCenter(g.Player.Add(image.Pt(dx, 0)))
		if r.RGBAAt(p.X, p.Y) != bg.color() {
			t.Fatal("light revealed unlit terrain")
		}
	}
}
