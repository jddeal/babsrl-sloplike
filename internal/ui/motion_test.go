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

func TestInventory(t *testing.T) {
	r := New()
	g := game.New(72)
	g.Pack[game.Carbine], g.Pack[game.Vest] = 1, 1
	g.Ground[g.Player] = g.Pack
	r.Draw(g, false, game.Effect{})
	for i := range g.Pack.List() {
		r.DrawInventory(g, i, Carry)
		if r.RGBAAt(side/2+18, rowStart+rowHeight*i) != gold.color() {
			t.Fatal("missing row selection")
		}
	}
	g.Pack = game.Pack{}
	r.DrawInventory(g, 0, Carry)
}

func TestThrowPlayback(t *testing.T) {
	r := New()
	for item, landing := range map[game.Item]game.EffectKind{game.RDG1: game.Puff, game.RDG5: game.Blast} {
		g := game.New(72)
		g.StartThrow(item)
		g.Cycle()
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
