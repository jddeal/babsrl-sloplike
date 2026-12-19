package game

import "testing"

func TestFactionStartingEquipment(t *testing.T) {
	for _, faction := range PlayableFactions() {
		want, weapon, armor := faction.Loadout()
		for _, g := range []*Game{NewRun(71, faction), NewSandbox(71, faction)} {
			if g.FactionName() != faction.Name() || g.Pack != want || g.Weapon != weapon ||
				g.Armor != armor || g.Loaded[g.Weapon] != weapon.Info().Magazine {
				t.Fatalf("incorrect starting equipment for %s", faction.Name())
			}
		}
	}
}

func TestSandboxSuppliesAndRespawn(t *testing.T) {
	g := NewSandbox(71, Loner)
	if !g.IsSandbox() || g.Visible(g.Exit) || len(g.Enemies) != len(catalog.enemies) {
		t.Fatal("sandbox should have every enemy kind and no exit")
	}
	var stock Pack
	for _, pile := range g.Ground {
		for item, n := range pile {
			stock[item] += n
		}
	}
	for item := Item(1); item < itemCount; item++ {
		if item.Info().Name != "" && stock[item] == 0 {
			t.Fatalf("sandbox is missing %s", item.Info().Name)
		}
	}
	e := g.Enemies[0]
	pos := e.Pos
	g.notice(e, g.Player)
	g.Act(Wait, Point{})
	if e.Pos != pos {
		t.Fatal("alert sandbox enemy moved")
	}
	g.Player = pos.Add(pt(-1, 0))
	e.HP = 1
	if !g.Act(Move, pt(1, 0)) || g.at(pos) != nil {
		t.Fatal("expected melee kill on turn of impact")
	}
	for waited := 1; waited <= 3; waited++ {
		g.Act(Wait, Point{})
		if waited < 3 && g.at(pos) != nil {
			t.Fatalf("respawned after only %d turns", waited)
		}
	}
	fresh := g.at(pos)
	if fresh == nil || fresh.Kind != e.Kind || fresh.Weapon != e.Weapon ||
		fresh.HP != fresh.MaxHP() || g.Corpses[pos.Y][pos.X] != "" {
		t.Fatal("enemy did not respawn in place after three turns")
	}
}

func TestSandboxDamageShowsArmorWithoutChangingHP(t *testing.T) {
	for _, armor := range []Item{None, Vest} {
		g := NewSandbox(71, Loner)
		g.Armor = armor
		enemy := g.Enemies[0]
		g.Player = enemy.Pos.Add(pt(-1, 0))
		shot := Effect{Kind: Shot, From: enemy.Pos, To: g.Player, Delta: -(20 - armor.Info().Protection)}
		g.resolveAttack(shot)
		if g.HP != 100 || g.Log[len(g.Log)-1].Delta != shot.Delta {
			t.Fatalf("sandbox should display damage %d without losing HP", shot.Delta)
		}
		effect := g.blast(g.Player, RDG5.Info())
		shown := false
		for _, hit := range effect.Hits {
			if hit.At == g.Player && hit.Delta == -(48-armor.Info().Protection) {
				shown = true
			}
		}
		if g.HP != 100 || !shown {
			t.Fatal("sandbox blast damage should also be display only")
		}
	}
}

func TestSandboxFOVToggleKeepsCombatSight(t *testing.T) {
	g := NewSandbox(71, Loner)
	g.Player = pt(47, 10)
	enemy := g.Enemies[0]
	g.Map[10][49] = Wall
	if g.Visible(enemy.Pos) {
		t.Fatal("wall did not block sight")
	}
	g.ToggleSandboxFOV()
	if !g.Visible(enemy.Pos) || len(g.Targets()) != 0 {
		t.Fatal("revealing the map should not reveal a shot through the wall")
	}
	g.Target = enemy
	if g.Begin(Fire, Point{}) != nil {
		t.Fatal("revealing the map allowed a shot through the wall")
	}
	g.ToggleSandboxFOV()
	if g.Visible(enemy.Pos) || g.Turn != 1 {
		t.Fatal("field of view was not restored for free")
	}
}
