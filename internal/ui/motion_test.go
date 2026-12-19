package ui

import (
	"bytes"
	"image"
	"testing"

	"stalkerl/internal/game"
)

func TestBulletTrajectory(t *testing.T) {
	for _, dest := range []image.Point{image.Pt(0, 1), image.Pt(12, 4), image.Pt(9, 9)} {
		e := game.Effect{Kind: game.Shot, From: image.Pt(10, 10), To: dest}
		center := func(p image.Point) image.Point { return image.Pt(p.X*cw+cw/2, p.Y*ch+ch/2) }
		prev := center(e.From)
		for tick := Duration(e); tick > 0; tick-- {
			p := bullet(e, tick)
			if p == prev || !p.In(image.Rect(prev.X-cw, prev.Y-ch, prev.X+cw+1, prev.Y+ch+1)) {
				t.Fatalf("discontinuous flight %v -> %v", prev, p)
			}
			prev = p
		}
		if prev != center(dest) {
			t.Fatal("bullet did not reach target")
		}
	}
}

func TestNumberLifetime(t *testing.T) {
	var ns Numbers
	ns.Add(image.Pt(5, 5), 0)
	ns.Add(image.Pt(5, 5), -11)
	ns.Add(image.Pt(5, 5), 12)
	if len(ns) != 2 {
		t.Fatal("expected damage and heal only")
	}
	r := New()
	r.Overlay(game.Effect{}, 0, ns)
	for range numberLife {
		ns.Tick()
	}
	if len(ns) != 0 {
		t.Fatal("numbers didn't expire")
	}
}

func TestHitPulseFollowsActorsAndFades(t *testing.T) {
	g, r := openField(), New()
	enemy := &game.Enemy{Pos: g.Player.Add(image.Pt(2, 0)), HP: 14}
	g.Enemies = []*game.Enemy{enemy}
	var hits Numbers
	hits.AddHit(g, enemy.Pos, -2)
	hits.AddHit(g, g.Player, -10)
	hits.AddHit(g, g.Player.Add(image.Pt(1, 0)), 0)
	enemy.Pos = enemy.Pos.Add(image.Pt(0, 1))
	r.Draw(g, false, game.Effect{})
	layer, _ := r.Overlay(game.Effect{}, 0, hits)
	for _, p := range []game.Point{g.Player, enemy.Pos} {
		box := cellRect(p)
		c := layer.RGBAAt(box.Min.X, box.Min.Y)
		if c.A == 0 || c.R <= c.G {
			t.Fatalf("missing red hit pulse at %v", p)
		}
		glyph := false
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				glyph = glyph || layer.RGBAAt(x, y) != c
			}
		}
		if !glyph {
			t.Fatalf("pulse hid the actor glyph at %v", p)
		}
	}
	for range numberLife / 2 {
		hits.Tick()
	}
	layer, _ = r.Overlay(game.Effect{}, 0, hits)
	c := cellRect(enemy.Pos).Min
	if len(hits) != 2 || layer.RGBAAt(c.X, c.Y).A != 0 {
		t.Fatal("body pulse should fade before the damage numbers")
	}
}

func TestTargetAlertFlashAndStatus(t *testing.T) {
	g, r := openField(), New()
	e := &game.Enemy{Pos: g.Player.Add(image.Pt(3, 0)), HP: 16}
	g.Enemies, g.Target = []*game.Enemy{e}, e
	r.Draw(g, false, game.Effect{})
	status := image.Rect(left, 675, right, 698)
	before := r.SubImage(status).(*image.RGBA)
	sample := func(src *image.RGBA) []byte {
		var pixels []byte
		for y := status.Min.Y; y < status.Max.Y; y++ {
			i := src.PixOffset(status.Min.X, y)
			pixels = append(pixels, src.Pix[i:i+4*status.Dx()]...)
		}
		return pixels
	}
	unaware := sample(before)
	turn := g.Begin(game.Fire, game.Point{})
	if turn == nil || !e.Alerted() || len(turn.Effect.Alerts) != 1 {
		t.Fatal("firing should immediately alert the target")
	}
	r.FlashAlerts(turn.Effect.Alerts)
	r.Draw(g, false, turn.Effect)
	if bytes.Equal(unaware, sample(r.RGBA)) {
		t.Fatal("target panel did not update when the enemy was alerted")
	}
	layer, _ := r.Overlay(game.Effect{}, 0, nil)
	p := cellRect(e.Pos).Min
	if layer.RGBAAt(p.X, p.Y) != ink(0xffb344).color() {
		t.Fatal("target did not flash amber")
	}
	for range alertFlashLife {
		r.TickAlerts()
	}
	_, bounds := r.Overlay(game.Effect{}, 0, nil)
	if !bounds.Empty() {
		t.Fatal("alert flash did not expire")
	}
}

func TestOverlayBoundsAndCleanup(t *testing.T) {
	r := New()
	g := openField()
	r.Draw(g, false, game.Effect{})
	shot := game.Effect{Kind: game.Shot, From: g.Player, To: g.Player.Add(image.Pt(5, 0))}
	var numbers Numbers
	numbers.Add(g.Player, -12)
	for remaining := Duration(shot); remaining > 0; remaining-- {
		layer, bounds := r.Overlay(shot, remaining, numbers)
		if bounds.Empty() || bounds.Dx()*bounds.Dy() >= Width*Height/16 {
			t.Fatalf("shot and damage number should occupy a small patch, got %v", bounds)
		}
		for y := 0; y < Height; y++ {
			for x := 0; x < Width; x++ {
				if layer.RGBAAt(x, y).A != 0 && !image.Pt(x, y).In(bounds) {
					t.Fatalf("stale or untracked overlay pixel at (%d, %d)", x, y)
				}
			}
		}
		numbers.Tick()
	}
	layer, bounds := r.Overlay(game.Effect{}, 0, nil)
	if !bounds.Empty() || bytes.Count(layer.Pix, []byte{0}) != len(layer.Pix) {
		t.Fatal("expired overlays should leave a transparent layer")
	}
}

func TestPlayerMuzzleFlashLightsNearbyTiles(t *testing.T) {
	g, r := openField(), New()
	g.Head = game.Binoculars
	e := &game.Enemy{Pos: g.Player.Add(image.Pt(8, 0)), HP: 16}
	g.Enemies, g.Target = []*game.Enemy{e}, e
	turn := g.Begin(game.Fire, image.Point{})
	if turn == nil || len(turn.Effect.Muzzle) != 9 {
		t.Fatal("a player shot should have a 3×3 muzzle flash in the open")
	}
	shot := turn.Effect
	r.Draw(g, false, shot)
	layer, _ := r.Overlay(shot, Duration(shot), nil)
	p := cellRect(g.Player.Add(image.Pt(0, -1))).Min
	if layer.RGBAAt(p.X, p.Y).A == 0 {
		t.Fatal("player muzzle flash did not light a neighboring tile")
	}
	layer, _ = r.Overlay(shot, Duration(shot)-5, nil)
	if layer.RGBAAt(p.X, p.Y).A != 0 {
		t.Fatal("player muzzle flash did not fade during the shot")
	}
}

func TestInventory(t *testing.T) {
	r := New()
	g := game.New(72)
	g.Pack[game.Carbine], g.Pack[game.Vest] = 1, 1
	g.Ground[g.Player] = g.Pack
	r.Draw(g, false, game.Effect{})
	for i := range g.Pack.List() {
		r.DrawInventory(g, Inventory{Mode: Carry, selected: i})
		if r.RGBAAt(side/2+18, rowStart+rowHeight*i) != gold.color() {
			t.Fatal("missing row selection")
		}
	}
	g.Pack = game.Pack{}
	r.DrawInventory(g, Inventory{Mode: Carry, selected: 0})
}

func TestThrowPlayback(t *testing.T) {
	r := New()
	for item, landing := range map[game.Item]game.EffectKind{game.RDG1: game.Puff, game.RDG5: game.Blast} {
		g := openField()
		g.StartThrow(item)
		g.Look(image.Pt(3, 0))
		r.Draw(g, false, game.Effect{})
		turn := g.Begin(game.Throw, game.Point{})
		if turn == nil {
			t.Fatal("no throw target")
		}
		for _, kind := range []game.EffectKind{game.Toss, landing} {
			if turn.Effect.Kind == game.Flash {
				r.Draw(g, false, turn.Effect)
				turn.Advance()
			}
			e := turn.Effect
			if e.Kind != kind || !Animated(e) {
				t.Fatalf("expected animated effect %d", kind)
			}
			r.Draw(g, false, e)
			overlay, bounds := r.Overlay(e, Duration(e), nil)
			first := bytes.Clone(overlay.Pix)
			next, _ := r.Overlay(e, Duration(e)/2, nil)
			if bounds.Empty() || bytes.Equal(first, next.Pix) {
				t.Fatal("missing animation")
			}
			turn.Advance()
		}
	}
}
