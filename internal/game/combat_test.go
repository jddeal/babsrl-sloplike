package game

import (
	"math/rand"
	"testing"
)

func TestDirectionalCoverAffectsBothShooters(t *testing.T) {
	for _, material := range []Tile{Crate, Rock} {
		for _, tc := range []struct {
			enemyShoots, crouched bool
			open, covered         int
		}{
			{open: 89, covered: 74},
			{enemyShoots: true, open: 89, covered: 74},
			{enemyShoots: true, crouched: true, open: 81, covered: 56},
		} {
			// Use a roll that hits an exposed defender and misses a covered one.
			var seed int64
			for ; seed < 100; seed++ {
				r := rand.New(rand.NewSource(seed))
				if tc.enemyShoots {
					w := PM.Info()
					r.Intn(w.MaxDamage - w.MinDamage + 1)
				}
				if roll := r.Intn(100); roll >= tc.covered && roll < tc.open {
					break
				}
			}
			for _, cover := range []bool{false, true} {
				g := arena()
				g.rng = rand.New(rand.NewSource(seed))
				e := g.Enemies[0]
				e.Pos = g.Player.Add(pt(3, 0))
				g.Enemies, g.Target = []*Enemy{e}, e
				g.Crouched = tc.crouched
				from, to := g.Player, e.Pos
				if tc.enemyShoots {
					from, to = to, from
				}
				if cover {
					p := Line(from, to)[2]
					g.Map[p.Y][p.X] = material
				}
				wantChance := tc.open
				if cover {
					wantChance = tc.covered
				}
				if got := g.rangedChance(PM.Info(), from, to, false, tc.crouched); got != wantChance {
					t.Fatalf("material %c, enemy shoots %t, crouched %t: chance %d, want %d", material, tc.enemyShoots, tc.crouched, got, wantChance)
				}
				var shot Effect
				if tc.enemyShoots {
					g.notice(e, g.Player)
					routes := g.Map.routes(g.Player)
					shot = g.enemyAction(e, &routes)
				} else {
					shot = g.Begin(Fire, Point{}).Effect
				}
				if shot.Kind != Shot || (shot.Delta < 0) == cover {
					t.Fatalf("material %c, enemy shoots %t, crouched %t: incorrect shot %+v", material, tc.enemyShoots, tc.crouched, shot)
				}
			}
		}
	}
}

func TestBurstPlayback(t *testing.T) {
	g := arena()
	g.CycleMode()
	if g.Mode() != Single {
		t.Fatal("PM has no burst mode")
	}
	g.Weapon = Carbine
	g.Pack[Carbine] = 1
	g.Loaded[Carbine] = 4
	g.CycleMode()
	g.Target = g.Enemies[1]
	g.HoldingBreath = true
	if g.Mode() != Burst || g.Turn != 1 {
		t.Fatal("switching should be free")
	}
	turn := g.Begin(Fire, Point{})
	for shot := 1; shot <= 3; shot++ {
		if turn.Effect.Kind != Shot || turn.Effect.From != g.Player || g.Loaded[Carbine] != 4-shot || g.Turn != 1 {
			t.Fatalf("wrong timing at round %d", shot)
		}
		if len(turn.Effect.Muzzle) == 0 {
			t.Fatalf("missing player muzzle flash at round %d", shot)
		}
		if !turn.Advance() || turn.Effect.Kind != Impact {
			t.Fatal("missing impact")
		}
		if !turn.Advance() {
			t.Fatal("expected next round or bandit response")
		}
	}
	if turn.Effect.From != g.Enemies[0].Pos || !turn.Advance() || turn.Effect.Kind != Impact || turn.Advance() || g.Turn != 2 || g.HoldingBreath {
		t.Fatal("expected one response after burst")
	}
	g.Target = g.Enemies[0]
	if !g.Act(Fire, Point{}) || g.Loaded[Carbine] != 0 || g.Turn != 3 {
		t.Fatal("could not fire partial burst")
	}
	g.CycleMode()
	if g.Mode() != Single || g.Turn != 3 {
		t.Fatal("mode did not wrap")
	}
}

func TestAutoMode(t *testing.T) {
	original := catalog.items[Carbine]
	defer func() { catalog.items[Carbine] = original }()
	catalog.items[Carbine].Modes = []FireMode{Single, Burst, Auto}
	g := arena()
	g.Weapon = Carbine
	g.Loaded[Carbine] = 10
	g.CycleMode()
	g.CycleMode()
	g.Target = g.Enemies[0]
	if !g.Act(Fire, Point{}) || g.Loaded[Carbine] != 5 || g.Turn != 2 {
		t.Fatal("auto should fire five rounds in one turn")
	}
}

func TestLootAndScore(t *testing.T) {
	sawMeat, sawWeapon, sawAmmo := false, false, false
	for seed := range int64(30) {
		g := arena()
		g.rng = rand.New(rand.NewSource(seed))
		b, r := g.Enemies[0], g.Enemies[1]
		b.Weapon = PM
		g.damage(b, b.HP)
		g.damage(r, r.HP)
		pile := g.Ground[b.Pos]
		if pile[BanditBadge] != 1 || g.Ground[r.Pos][BanditBadge] != 0 {
			t.Fatal("incorrect faction drops")
		}
		sawMeat = sawMeat || g.Ground[r.Pos][Meat] > 0
		sawWeapon = sawWeapon || pile[PM] > 0
		sawAmmo = sawAmmo || pile[Rounds] > 0
		g.Player = b.Pos
		g.TakeLoot(BanditBadge)
		g.TakeLoot(BanditBadge)
		pile[BanditBadge] = 0
		if g.Ground[b.Pos] != pile || g.Pack[BanditBadge] != 1 || g.Turn != 1 {
			t.Fatal("looting changed unselected stacks, time or score")
		}
		g.Drop(BanditBadge)
		g.TakeLoot(BanditBadge)
		if g.Pack[BanditBadge] != 1 {
			t.Fatal("duplicated score")
		}
	}
	if !sawMeat || !sawWeapon || !sawAmmo {
		t.Fatal("missing possible loot")
	}
}

func TestSpareWeapons(t *testing.T) {
	g := arena()
	g.Loaded[PM] = 3
	g.Drop(PM)
	g.Player = pt(12, 12)
	g.place(g.Player, PM, 1)
	g.Pickup()
	if g.Loaded[PM] != 0 {
		t.Fatal("copy inherited dropped magazine")
	}
	g.ToggleEquip(PM)
	g.Player = pt(10, 10)
	g.Pickup()
	if g.Pack[Rounds] != 7 || g.Pack[PM] != 2 {
		t.Fatal("missing spare magazine rounds")
	}
	g.Drop(PM)
	if g.Weapon != PM || g.Pack[PM] != 1 {
		t.Fatal("dropping spare disarmed player")
	}
}

func TestBlastObjectsLootAndFire(t *testing.T) {
	g := arena()
	g.Enemies = nil
	center := pt(12, 10)
	g.Map[10][13] = WoodWall
	g.Map[11][12] = Door
	g.Map[9][12] = Crate
	g.Map[10][11] = DryGrass
	g.Map[10][10] = DryGrass
	g.Map[9][11] = Water
	g.Map[11][11] = Wall
	g.place(center, PM, 1)
	g.storeMagazine(center, PM, 6)
	g.place(pt(14, 10), Medkit, 1)
	g.blast(center, RDG5.Info())
	if g.Ground[center] != (Pack{}) || len(g.magazines) != 0 || g.Ground[pt(14, 10)][Medkit] != 1 {
		t.Fatal("loot destruction didn't respect cover")
	}
	for _, p := range []Point{pt(13, 10), pt(12, 11), pt(12, 9), pt(11, 10), pt(10, 10)} {
		if g.Map.At(p) != Ash || g.Flames[p.Y][p.X] == 0 {
			t.Fatalf("expected burning debris at %v", p)
		}
	}
	if g.Map[9][11] != Water || g.Map[11][11] != Wall {
		t.Fatal("destroyed nonflammable tiles")
	}
	g.burn()
	hp := g.HP
	for range 4 {
		g.Act(Wait, Point{})
	}
	if g.HP != hp-3*FireDamage || g.Flames != ([Height][Width]uint8{}) {
		t.Fatal("wrong fire lifetime or damage")
	}
}

func TestFireSpread(t *testing.T) {
	g := arena()
	g.Enemies = nil
	for y := range g.Map {
		for x := range g.Map[y] {
			g.Map[y][x] = DryGrass
		}
	}
	g.ignite(pt(10, 10), 3)
	for range 3 {
		g.Act(Wait, Point{})
	}
	spread := false
	for y, row := range g.Map {
		for x, tile := range row {
			if tile != Ash {
				continue
			}
			dist := Distance(pt(x, y), g.Player)
			if dist > 2 {
				t.Fatal("fire spread too far")
			}
			if dist > 0 {
				spread = true
			}
		}
	}
	if !spread || g.Flames != ([Height][Width]uint8{}) {
		t.Fatal("fire did not spread then expire")
	}
}

func TestSmokeVariesAndRespectsWalls(t *testing.T) {
	plume := func(seed int64) [Height][Width]uint8 {
		g := arena()
		g.rng = rand.New(rand.NewSource(seed))
		g.Enemies = nil
		for y := range g.Map {
			g.Map[y][14] = Wall
		}
		g.land(Effect{Kind: Toss, Item: RDG1, To: pt(13, 10)})
		for range 3 {
			g.Act(Wait, Point{})
		}
		for _, row := range g.Smoke {
			for _, v := range row[14:] {
				if v > 0 {
					t.Fatal("smoke passed solid wall")
				}
			}
		}
		return g.Smoke
	}
	if plume(37) == plume(38) || plume(37) != plume(37) {
		t.Fatal("expected distinct but reproducible plumes")
	}
}
