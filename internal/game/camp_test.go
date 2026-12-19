package game

import "testing"

func TestSwampExitLeadsToCampAndCampExitExtracts(t *testing.T) {
	g := New(71)
	g.HP, g.Loaded[g.Weapon] = 69, 3
	g.Player = g.Exit.Add(pt(-1, 0))
	g.Map[g.Player.Y][g.Player.X] = Grass
	g.Target = g.Enemies[0]
	g.Blood[g.Player.Y][g.Player.X] = 5
	pack := g.Pack
	g.SetLighting(Night)
	if !g.Act(Move, pt(1, 0)) || g.Over() || g.Level() != 2 || g.Turn != 2 {
		t.Fatal("the swamp exit should enter the camp without ending the run")
	}
	if g.Pack != pack || g.Loaded[g.Weapon] != 3 || g.HP != 69 || g.Lighting() != Night ||
		g.Target != nil || g.Blood != ([Height][Width]uint8{}) {
		t.Fatal("transition should carry the player and reset terrain effects")
	}
	routes := g.Map.routes(g.Player)
	var stash Point
	var campfires, vehicles, floors int
	for y, row := range g.Map {
		for x, tile := range row {
			switch tile {
			case Stash:
				stash = pt(x, y)
			case Campfire:
				if g.Light[y][x] != Firelight {
					t.Fatal("campfire did not light the camp")
				}
				campfires++
			case RustedVehicle:
				vehicles++
			case WarehouseFloor:
				floors++
			}
		}
	}
	if campfires != 1 || vehicles == 0 || floors == 0 || routes[stash.Y][stash.X] == 0 ||
		routes[g.Exit.Y][g.Exit.X] == 0 || len(g.Enemies) == 0 || g.Ground[stash][Medkit] == 0 {
		t.Fatal("missing camp features or reachable stash and exit")
	}
	g.Player = stash
	g.TakeLoot(Medkit)
	if g.Pack[Medkit] <= pack[Medkit] || g.Ground[stash][Medkit] != 0 {
		t.Fatal("stash loot should use the searchable loot workflow")
	}
	g.Player = g.Exit.Add(pt(-1, 0))
	if !g.Act(Move, pt(1, 0)) || !g.Over() {
		t.Fatal("camp exit should finish the run")
	}
}

func TestAllEnemyFactionsDropPatches(t *testing.T) {
	for kind, info := range catalog.enemies {
		g := arena()
		e := &Enemy{Pos: pt(14, 10), Kind: kind, HP: info.HP}
		g.Enemies = []*Enemy{e}
		g.damage(e, e.HP)
		patch := catalog.factions[info.Faction].patch
		if patch == None || g.Ground[e.Pos][patch] != 1 || patch.FactionPatch() != e.FactionName() {
			t.Fatalf("%s did not drop one lootable faction patch", kind)
		}
		g.Player = e.Pos
		g.TakeLoot(patch)
		if g.Pack[patch] != 1 {
			t.Fatalf("%s patch could not be looted", kind)
		}
	}
}
