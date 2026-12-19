package game

import "testing"

func TestStartingLightsAndOptics(t *testing.T) {
	for seed := range int64(50) {
		g := New(seed)
		if g.Head != None || g.Pack[ChemLight] != 1 || g.Pack[Headlamp] != 0 || g.Pack[NVGs] != 0 ||
			g.Pack[Binoculars] != 0 || g.Visible(g.Exit) {
			t.Fatalf("seed %d: incorrect starting visibility or pack", seed)
		}
		found := Pack{}
		for _, pile := range g.Ground {
			for i, n := range pile {
				found[i] += n
			}
		}
		if found[Headlamp] == 0 || found[NVGs] == 0 || found[Binoculars] == 0 || found[ChemLight] == 0 {
			t.Fatalf("seed %d: missing light sources", seed)
		}
	}
}

func TestOpticsAndTargetLoss(t *testing.T) {
	g := arena()
	g.Pack[Headlamp], g.Pack[NVGs], g.Pack[Binoculars] = 1, 1, 1
	g.Enemies = g.Enemies[:1]
	g.Enemies[0].Pos = pt(20, 10)
	check := func(r float64) {
		t.Helper()
		if g.SightRange() != r || !g.Visible(pt(10+int(r), 10)) || g.Visible(pt(11+int(r), 10)) {
			t.Fatalf("wrong sight range, want %g", r)
		}
	}
	check(5)
	if !g.Visible(pt(14, 13)) || g.Visible(pt(14, 14)) {
		t.Fatal("daylight sight should be circular")
	}
	g.ToggleEquip(NVGs)
	check(0)
	if !g.NVGBlinded() || g.NightVisionActive() {
		t.Fatal("daylight should blind the wearer")
	}
	g.ToggleEquip(Binoculars)
	check(10)
	g.Cycle()
	g.SetLighting(Night)
	check(2.5)
	if g.Target != nil || !g.Visible(pt(12, 11)) || g.Visible(pt(12, 12)) {
		t.Fatal("darkness should halve the circle and clear a lost target")
	}
	g.ToggleEquip(Headlamp)
	check(5)
	g.ToggleEquip(NVGs)
	check(10)
	g.Cycle()
	if g.Target == nil || g.Equipped(Headlamp) || !g.NightVisionActive() || g.Turn != 1 {
		t.Fatal("active NVGs should swap for free and reveal the target")
	}
	g.SetLighting(Underground)
	check(10)
	g.Drop(NVGs)
	check(2.5)
	if g.Target != nil || g.Head != None || g.Act(Fire, Point{}) {
		t.Fatal("lost sight but kept firing underground")
	}
}

func TestDaylightNVGsBlockLitTargets(t *testing.T) {
	g := arena()
	g.Pack[NVGs] = 1
	e := g.Enemies[0]
	g.illuminate(e.Pos, 1, Glow)
	g.Cycle()
	if g.Target == nil {
		t.Fatal("expected a target before putting on NVGs")
	}
	g.ToggleEquip(NVGs)
	if g.Target != nil || len(g.Targets()) != 0 || g.Visible(e.Pos) || g.SmokeVisible(e.Pos) || len(g.muzzleFlash(e.Pos)) != 0 {
		t.Fatal("daylight NVGs should hide even lit tiles and clear the target")
	}
	g.ToggleEquip(NVGs)
	if !g.Visible(e.Pos) || g.Turn != 1 {
		t.Fatal("removing the goggles should restore daylight vision for free")
	}
}

func TestWaitingExtendsSightUntilMoving(t *testing.T) {
	for _, test := range []struct {
		lighting Lighting
		ranges   []float64
	}{
		{Daylight, []float64{5, 7, 9, 10, 10}},
		{Night, []float64{2.5, 4.5, 6.5, 8.5, 10}},
	} {
		g := arena()
		g.Enemies = nil
		g.SetLighting(test.lighting)
		g.Map[11][10] = Wall
		for i, radius := range test.ranges {
			if i > 0 {
				g.Act(Wait, Point{})
			}
			if g.SightRange() != radius || !g.Visible(g.Player.Add(pt(int(radius), 0))) ||
				g.Visible(g.Player.Add(pt(int(radius)+1, 0))) || g.Visible(pt(10, 12)) {
				t.Fatalf("%s after %d waits: expected radius %g and intact occlusion", test.lighting, i, radius)
			}
		}
		if !g.Act(Move, pt(1, 0)) || g.SightRange() != test.ranges[0] {
			t.Fatalf("%s: movement should reset sight", test.lighting)
		}
	}
	g := arena()
	g.Head = NVGs
	g.Act(Wait, Point{})
	if g.SightRange() != 0 {
		t.Fatal("waiting should not restore sight through daylight NVGs")
	}
}

func TestSurveyedTilesKeepSightWhileWithinTheirRadius(t *testing.T) {
	g := arena()
	g.Enemies = nil
	g.Act(Wait, Point{})
	kept, lost, newlyInRange := pt(16, 10), pt(3, 10), pt(18, 10)
	if !g.Visible(kept) || !g.Visible(lost) || g.Visible(newlyInRange) {
		t.Fatal("incorrect sight before moving")
	}
	g.Act(Move, pt(1, 0))
	if !g.Visible(kept) || g.Visible(lost) || g.Visible(newlyInRange) {
		t.Fatal("movement should keep only previously surveyed tiles within range")
	}
	g.Map[10][13] = Wall
	if g.Visible(kept) {
		t.Fatal("a wall should occlude a surveyed tile")
	}
	g.Map[10][13] = Grass
	g.Act(Move, pt(-1, 0))
	if !g.Visible(kept) || g.Visible(lost) {
		t.Fatal("leaving a surveyed tile's range should end its extended sight")
	}
}

func TestEnemyMuzzleFlashIsPlaybackOnly(t *testing.T) {
	g := arena()
	g.SetLighting(Night)
	enemy := g.Enemies[0]
	turn := g.Begin(HoldBreath, Point{})
	if !turn.Advance() || turn.Effect.Kind != Shot || turn.Effect.From != enemy.Pos || len(turn.Effect.Muzzle) != 9 {
		t.Fatalf("expected a 3x3 enemy muzzle flash, got %+v", turn.Effect)
	}
	for _, p := range turn.Effect.Muzzle {
		if Distance(p, enemy.Pos) > 1 || g.Visible(p) || g.Light[p.Y][p.X] != Dark {
			t.Fatalf("flash granted sight or light at %v", p)
		}
	}
	if len(g.Targets()) != 0 {
		t.Fatal("flash made an enemy targetable")
	}
	g.Map[10][14] = Wall
	for _, p := range g.muzzleFlash(enemy.Pos) {
		if p == enemy.Pos || p == pt(16, 10) {
			t.Fatalf("flash crossed a wall at %v", p)
		}
	}
}

func TestChemLight(t *testing.T) {
	g := arena()
	g.Enemies = nil
	g.Pack[ChemLight] = 1
	p := pt(19, 10)
	g.StartThrow(ChemLight)
	*g.Cursor = p
	if g.Visible(p) || !g.Act(Throw, Point{}) || g.Pack[ChemLight] != 0 || !g.Visible(p) || !g.Visible(pt(22, 10)) {
		t.Fatal("blind throw did not light the landing site")
	}
	assertLightFalloff(t, g, p, ChemLight.Info().EffectRadius)
	g.Enemies = []*Enemy{{Pos: p, HP: 16}}
	g.Cycle()
	if g.Target == nil {
		t.Fatal("illuminated enemy should be targetable")
	}
	g.ToggleExamine()
	g.Cycle()
	if *g.Cursor != p {
		t.Fatal("examine missed distant lit enemy")
	}
	g.ToggleExamine()
	g.Enemies = nil
	g.Target = nil
	for range ChemLight.Info().EffectDuration - 1 {
		g.Act(Wait, Point{})
	}
	if !g.Visible(p) {
		t.Fatal("light expired early")
	}
	g.Act(Wait, Point{})
	if g.Light[p.Y][p.X] != Dark || len(g.ChemLights) != 0 {
		t.Fatal("expired light persisted")
	}
}

func assertLightFalloff(t *testing.T, g *Game, source Point, radius int) {
	t.Helper()
	previous := uint8(101)
	for d := 0; d <= radius; d++ {
		strength := g.LightStrength[source.Y][source.X+d]
		if strength == 0 || strength >= previous {
			t.Fatalf("light at distance %d has strength %d after %d", d, strength, previous)
		}
		previous = strength
	}
	if g.LightStrength[source.Y][source.X+radius+1] != 0 {
		t.Fatal("light extended past its radius")
	}
}

func TestFireFalloffAndDarkness(t *testing.T) {
	g := arena()
	g.Enemies = nil
	p := pt(22, 10)
	g.ignite(p, 1)
	g.relight()
	assertLightFalloff(t, g, p, FireRadius)
	for y := range Height {
		for x := range Width {
			q := pt(x, y)
			if g.withinSight(q) {
				continue
			}
			dx, dy := x-p.X, y-p.Y
			want := dx*dx+dy*dy <= FireRadius*(FireRadius+1)
			if g.Visible(q) != want {
				t.Fatalf("wrong visibility at %v", q)
			}
		}
	}
	g.Map[11][22] = Wall
	g.relight()
	if g.Light[12][22] != Dark {
		t.Fatal("wall failed to block light from its source")
	}
	g.Act(Wait, Point{})
	if g.Visible(p) {
		t.Fatal("unlit ashes remained visible")
	}
}

func TestFlashPrecedesDestruction(t *testing.T) {
	g := arena()
	p := pt(19, 10)
	g.Enemies = nil
	g.Pack[RDG5] = 1
	g.Map[10][20] = Crate
	g.place(p, Medkit, 1)
	g.StartThrow(RDG5)
	*g.Cursor = p
	turn := g.Begin(Throw, Point{})
	if turn == nil || turn.Effect.Kind != Toss || g.Visible(p) {
		t.Fatal("bad blind throw")
	}
	if !turn.Advance() || turn.Effect.Kind != Flash || !g.Visible(p) || g.Map[10][20] != Crate || g.Ground[p][Medkit] != 1 || g.Visible(pt(16, 10)) {
		t.Fatal("flash did not reveal the intact blast site in isolation")
	}
	if !turn.Advance() || turn.Effect.Kind != Blast || g.Map[10][20] != Ash || g.Ground[p][Medkit] != 0 || g.Light[p.Y][p.X] != Firelight {
		t.Fatal("incorrect blast aftermath")
	}
	for turn.Advance() {
	}
	if g.Turn != 2 {
		t.Fatal("flash should not add a turn")
	}
}

func TestCoverMaterials(t *testing.T) {
	g := arena()
	for terrain, expected := range map[Tile]int{Reeds: 0, Grass: 0, Tree: 1, WoodWall: 1, Door: 1, Crate: 1, Wall: 2, Rock: 2} {
		g.Map[10][11] = terrain
		if terrain.Cover() != expected {
			t.Fatalf("wrong cover color for %c", terrain)
		}
		if expected > 0 && (g.ShotCoverPenalty(pt(14, 10), g.Player, false) != 15 || g.ShotCoverPenalty(pt(14, 10), g.Player, true) != 25) {
			t.Fatal("protection varies by material")
		}
	}
	for _, material := range []Tile{Crate, WoodWall, Door, Rock, Wall} {
		g.Map[10][11] = Grass
		g.Map[10][13] = material
		g.Enemies[1].Pos = pt(14, 10)
		for _, weapon := range []Item{PM, Carbine} {
			shot := g.continueMiss(Effect{Kind: Shot, From: g.Player, To: pt(12, 10), Item: weapon}, 8)
			want := weapon == Carbine && material.destructible()
			if (shot.Delta < 0) != want {
				t.Fatalf("%s against %c", weapon.Info().Name, material)
			}
		}
	}
}
