package game

import (
	"slices"
	"testing"
)

func TestThrowAiming(t *testing.T) {
	g := arena()
	g.Pack[RDG5] = 1
	g.StartThrow(RDG5)
	g.Cycle()
	if *g.Cursor != g.Enemies[1].Pos {
		t.Fatal("throw did not select nearest enemy")
	}
	g.Cycle()
	if *g.Cursor != g.Enemies[0].Pos {
		t.Fatal("throw did not cycle")
	}
	g.Map[10][12] = Wall
	for _, p := range []Point{g.Player, pt(12, 10), pt(10, 20)} {
		*g.Cursor = p
		if g.Act(Throw, Point{}) || g.ThrowProblem(p) == "" {
			t.Fatalf("accepted invalid throw at %v", p)
		}
	}
	g.CancelThrow()
	if g.Cursor != nil || g.Throwing != None || g.Turn != 1 || g.Pack[RDG5] != 1 {
		t.Fatal("aim or cancel cost an item or turn")
	}
}

func TestBlindThrow(t *testing.T) {
	for _, tile := range []Tile{Grass, Wall, WoodWall, Door, Tree, Rock, Crate, Water} {
		g := arena()
		g.Enemies = nil
		g.Pack[Rations] = 1
		g.Map[10][16] = tile
		g.StartThrow(Rations)
		aim := pt(17, 10)
		*g.Cursor = aim
		if g.Visible(aim) || g.ThrowProblem(aim) != "" || !slices.Equal(g.PreviewThrow(aim), Line(g.Player, aim)) {
			t.Fatalf("blind aim rejected or revealed hidden %c", tile)
		}
		want := aim
		if tile != Grass && tile != Water {
			want = pt(15, 10)
		}
		turn := g.Begin(Throw, Point{})
		if turn == nil || turn.Effect.To != want || !turn.Advance() || g.Ground[want][Rations] != 1 {
			t.Fatalf("throw past %c should land at %v", tile, want)
		}
	}
}

func TestBlindThrowStopsAtVisibleCover(t *testing.T) {
	g := arena()
	g.Map[10][12] = Tree
	g.Pack[ChemLight] = 1
	g.StartThrow(ChemLight)
	*g.Cursor = pt(13, 10)
	want := pt(11, 10)
	if !slices.Equal(g.PreviewThrow(*g.Cursor), []Point{g.Player, want}) ||
		!g.Act(Throw, Point{}) || g.ChemLights[want].Expires == 0 || g.Turn != 2 {
		t.Fatal("a visible tree should stop the throw on the near side")
	}
}

func TestBlindGrenadeKeepsOriginalRayUntilImpact(t *testing.T) {
	g := arena()
	g.Enemies = nil
	g.Pack[RDG5] = 1
	g.StartThrow(RDG5)
	aim, crate := pt(18, 13), pt(16, 12)
	*g.Cursor = aim
	g.Map[crate.Y][crate.X] = Crate
	turn := g.Begin(Throw, Point{})
	want := Line(g.Player, aim)[:7]
	if turn == nil || turn.Effect.To != crate || !slices.Equal(turn.Effect.Path, want) {
		t.Fatal("grenade should follow the original throw line to the hidden crate")
	}
	if !turn.Advance() || turn.Effect.Kind != Flash || turn.Effect.To != crate ||
		!turn.Advance() || turn.Effect.Kind != Blast || turn.Effect.To != crate || g.Map.At(crate) != Ash {
		t.Fatal("grenade did not flash and detonate on the crate")
	}
}

func TestBlindThrowHitsFirstEnemy(t *testing.T) {
	g := arena()
	enemy := g.Enemies[0]
	enemy.Pos = pt(16, 10)
	g.Pack[Rations] = 1
	g.StartThrow(Rations)
	*g.Cursor = pt(17, 10)
	hp := enemy.HP
	if !slices.Equal(g.PreviewThrow(*g.Cursor), Line(g.Player, *g.Cursor)) {
		t.Fatal("preview revealed a hidden enemy")
	}
	turn := g.Begin(Throw, Point{})
	if turn == nil || turn.Effect.To != enemy.Pos || !turn.Advance() ||
		enemy.HP != hp-Rations.Info().ImpactDamage || g.Ground[enemy.Pos][Rations] != 1 {
		t.Fatal("thrown item passed through an enemy")
	}
}

func TestThrowClosedCornerAndUnrecoverableLanding(t *testing.T) {
	g := arena()
	g.Enemies = nil
	g.Map[10][11], g.Map[11][10] = Rock, Wall
	g.StartThrow(PM)
	*g.Cursor = pt(16, 16)
	turn := g.Begin(Throw, Point{})
	if turn == nil || turn.Effect.To != g.Player || !turn.Advance() || g.GroundLoaded(PM) != 8 {
		t.Fatal("throw squeezed through a closed corner or lost the magazine")
	}

	g = arena()
	g.Enemies = nil
	g.Map[10][16] = Water
	g.StartThrow(PM)
	*g.Cursor = pt(16, 10)
	if !g.Act(Throw, Point{}) || g.Ground[pt(15, 10)][PM] != 1 {
		t.Fatal("blind throw left gear in deep water")
	}
}

func TestThrowAndRecover(t *testing.T) {
	g := arena()
	g.StartThrow(PM)
	g.Cycle()
	rat := g.Enemies[1]
	p := rat.Pos
	turn := g.Begin(Throw, Point{})
	if turn == nil || turn.Effect.Kind != Toss || g.Weapon != None || g.Pack[PM] != 0 || rat.HP != 16 || g.Ground[p][PM] != 0 {
		t.Fatal("unexpected in-flight state")
	}
	if !turn.Advance() || turn.Effect.Kind != Impact || rat.HP != 16-PM.Info().ImpactDamage || g.Ground[p][PM] != 1 {
		t.Fatal("missing impact damage or dropped item")
	}
	for turn.Advance() {
	}
	g.Player = p
	g.Pickup()
	if g.Turn != 2 || g.Pack[PM] != 1 || g.Loaded[PM] != 8 {
		t.Fatal("lost gun or ammunition")
	}
}

func TestBlast(t *testing.T) {
	g := arena()
	g.Pack[RDG5] = 1
	center := pt(12, 10)
	g.Enemies[0].Pos = center
	g.Enemies[1].Pos = pt(12, 11)
	behindWall := &Enemy{Pos: pt(14, 10), HP: 16}
	g.Map[10][13] = Wall
	g.Enemies = append(g.Enemies, behindWall)
	g.StartThrow(RDG5)
	*g.Cursor = center
	turn := g.Begin(Throw, Point{})
	if !turn.Advance() || turn.Effect.Kind != Flash {
		t.Fatal("expected flash before blast")
	}
	if len(g.Enemies) != 3 || g.HP != 100 || !turn.Advance() || turn.Effect.Kind != Blast || len(turn.Effect.Hits) != 3 {
		t.Fatal("blast did not resolve on landing")
	}
	if g.HP != 100-(RDG5.Info().BlastDamage(2)-Jacket.Info().Protection) || len(g.Enemies) != 1 || behindWall.HP != 16 {
		t.Fatal("self damage, wall protection or blast kills wrong")
	}
	for turn.Advance() {
	}
	if g.Pack[RDG5] != 0 || g.Ground[center][RDG5] != 0 || g.Turn != 2 || behindWall.Pos == pt(14, 10) {
		t.Fatal("wrong turn after multi-kill")
	}
}

func TestSmoke(t *testing.T) {
	g := arena()
	g.Pack[RDG1] = 1
	b := g.Enemies[0]
	g.notice(b, g.Player)
	g.Enemies = g.Enemies[:1]
	g.Target = b
	g.StartThrow(RDG1)
	*g.Cursor = pt(13, 10)
	if !g.Act(Throw, Point{}) || g.Target != nil || g.Visible(b.Pos) || b.cooldown != 0 || g.HP != 100 || len(g.Targets()) != 0 {
		t.Fatal("smoke must screen both sides immediately")
	}
	g.Enemies = nil
	for age, radius := range []int{1, 2, 3, 3, 3, 3, 3, 2, 1, 0} {
		if age != 0 {
			g.Act(Wait, Point{})
		}
		// The cloud has an irregular edge but stays within its growth limit.
		for y, row := range g.Smoke {
			for x, density := range row {
				if density > 0 && Distance(pt(13, 10), pt(x, y)) > radius {
					t.Fatalf("age %d smoke beyond radius %d", age, radius)
				}
			}
		}
		if g.Smoke[10][13] != uint8(min(3, RDG1.Info().EffectDuration-age)) {
			t.Fatalf("wrong density at age %d", age)
		}
		if !g.Visible(g.Player) {
			t.Fatal("lost player in smoke")
		}
	}
	if !g.Visible(b.Pos) || len(g.clouds) != 0 {
		t.Fatal("smoke never cleared")
	}
}

func TestHoldBreath(t *testing.T) {
	g := arena()
	b := g.Enemies[0]
	base := g.Chance(b)
	if !g.Act(HoldBreath, Point{}) || g.Turn != 2 || g.Chance(b) != base+g.Weapon.Info().BreathAccuracyBonus {
		t.Fatal("missing accuracy bonus or turn cost")
	}
	if g.Act(HoldBreath, Point{}) || g.Act(Fire, Point{}) || !g.HoldingBreath {
		t.Fatal("invalid action spent or stacked bonus")
	}
	g.Target = b
	if !g.Act(Fire, Point{}) || g.HoldingBreath || g.Chance(b) != base {
		t.Fatal("bonus persisted after firing")
	}
	g.Act(HoldBreath, Point{})
	g.Act(Move, pt(1, 0))
	if g.HoldingBreath {
		t.Fatal("movement did not end held breath")
	}
}

func TestGrenadeDestroysFlammableTerrain(t *testing.T) {
	for _, tile := range []Tile{Bridge, Door, WoodWall, Crate, Tree, DryGrass} {
		g := arena()
		g.Enemies = nil
		g.Pack[RDG5] = 1
		g.Map[10][14] = tile
		g.Map[11][14] = Bridge
		g.Map[10][17] = Bridge
		g.Blood[11][14] = 4
		g.StartThrow(RDG5)
		*g.Cursor = pt(14, 10)
		turn := g.Begin(Throw, Point{})
		if turn == nil || !turn.Advance() || turn.Effect.Kind != Flash || g.Map[10][14] != tile {
			t.Fatalf("expected intact %c during flash", tile)
		}
		if !turn.Advance() || turn.Effect.Kind != Blast {
			t.Fatalf("no blast on %c", tile)
		}
		if tile == Bridge {
			if g.Map[10][14] != Water || g.Flames[10][14] > 0 {
				t.Fatal("blasted bridge should expose water")
			}
		} else if g.Map[10][14] != Ash || g.Flames[10][14] == 0 {
			t.Fatalf("expected burning ash on %c", tile)
		}
		if g.Map[11][14] != Water || g.Map.step(pt(13, 11), pt(14, 11)) || g.Map[10][17] != Bridge {
			t.Fatal("only the bridge sections inside the blast should collapse")
		}
		wet := turn.Effect.RippleSources
		if !slices.Contains(wet, pt(14, 11)) || slices.Contains(wet, pt(17, 10)) || g.Blood[11][14] != 0 {
			t.Fatal("collapsed bridge should expose clean water and seed a ripple")
		}
	}
}

func TestSmokeGrenadeLeavesBridgeIntact(t *testing.T) {
	g := arena()
	g.Enemies = nil
	g.Map[10][14], g.Map[11][14] = Bridge, Door
	g.Pack[RDG1] = 1
	g.StartThrow(RDG1)
	*g.Cursor = pt(14, 10)
	if !g.Act(Throw, Point{}) || g.Map[10][14] != Bridge || g.Map[11][14] != Door {
		t.Fatal("smoke grenade damaged flammable tiles")
	}
}
