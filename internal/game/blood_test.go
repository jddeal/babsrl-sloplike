package game

import (
	"math/rand"
	"testing"
)

func TestBulletSplatterContinuesPastImpact(t *testing.T) {
	for _, stray := range []bool{false, true} {
		splatters := 0
		for seed := range int64(32) {
			g := arena()
			g.bloodRNG = rand.New(rand.NewSource(seed))
			g.Enemies[0].Pos = pt(13, 11)
			g.Enemies[1].Pos = pt(14, 11)
			shot := Effect{Kind: Shot, From: g.Player, To: g.Enemies[0].Pos, Delta: -1}
			want := pt(14, 11)
			if stray {
				shot = g.continueMiss(shot, 1)
				want = pt(15, 12)
			}
			turn := Turn{g: g, Effect: shot}
			turn.Advance()
			var allowed [Height][Width]uint8
			allowed[want.Y][want.X] = g.Blood[want.Y][want.X]
			if g.Blood != allowed || turn.Effect.Kind != Impact {
				t.Fatalf("stray %t splatter must land one cell farther along the ray at %v", stray, want)
			}
			if allowed[want.Y][want.X] > 0 {
				splatters++
			}
			if g.rng.Int63() != rand.New(rand.NewSource(3)).Int63() {
				t.Fatal("splatter consumed a combat roll")
			}
		}
		if splatters == 0 || splatters == 32 {
			t.Fatalf("stray %t produced %d splatters in 32 hits", stray, splatters)
		}
	}
}

func TestPlayerAndEnemyDeathPools(t *testing.T) {
	for _, player := range []bool{false, true} {
		g := arena()
		g.bloodRNG = rand.New(rand.NewSource(1))
		e := g.Enemies[0]
		at := e.Pos
		if player {
			at = g.Player
		}
		water, wall := at.Add(pt(-1, 0)), at.Add(pt(1, 0))
		g.Map[water.Y][water.X], g.Map[wall.Y][wall.X] = Water, Wall
		if player {
			g.hurtPlayer(g.HP, "Lethal damage.")
		} else {
			g.damage(e, e.HP)
		}
		if g.Blood[at.Y][at.X] != 7 || g.Blood[water.Y][water.X] != 0 || g.Blood[wall.Y][wall.X] != 0 {
			t.Fatal("expected a dark center with clean water and walls")
		}
		count := 0
		for y, row := range g.Blood {
			for x, blood := range row {
				if blood > 0 {
					count++
					if Distance(at, pt(x, y)) > 1 {
						t.Fatal("pool exceeded adjacent tiles")
					}
				}
			}
		}
		if count < 3 || count > 5 {
			t.Fatalf("pool covers %d tiles", count)
		}
	}
}
