package game

import "testing"

func TestPickupAndDrop(t *testing.T) {
	g := arena()
	g.Pack = Pack{Rounds: 4}
	g.Ground = map[Point]Pack{g.Player: {Medkit: 1, Bandage: 2, Rations: 1, Rounds: 8}}
	g.Pickup()
	want := Pack{Medkit: 1, Bandage: 2, Rations: 1, Rounds: 12}
	if g.Pack != want || len(g.Ground) != 0 {
		t.Fatal("pickup didn't transfer pile")
	}
	g.Drop(Bandage)
	g.Drop(Rounds)
	if g.Pack != (Pack{Medkit: 1, Bandage: 1, Rations: 1, Rounds: 4}) || g.Ground[g.Player] != (Pack{Bandage: 1, Rounds: 8}) {
		t.Fatal("incorrect split")
	}
	g.Drop(Rounds)
	g.Drop(Rounds)
	g.Drop(Bandage)
	g.Drop(Medkit)
	g.Drop(Rations)
	if g.Pack != (Pack{}) || g.Ground[g.Player] != want {
		t.Fatal("items lost or duplicated")
	}
	g.Pickup()
	g.Pickup()
	if g.Pack != want || g.Turn != 1 || g.HP != 100 {
		t.Fatal("pickup consumed turn or duplicated items")
	}
	g.Loaded[g.Weapon] = 0
	g.Act(Reload, Point{})
	if g.Pack[Rounds] != 4 || g.Loaded[g.Weapon] != 8 {
		t.Fatal("reload didn't use inventory rounds")
	}
}

func TestConsume(t *testing.T) {
	g := arena()
	g.Pack = Pack{Medkit: 1, Bandage: 2, Rations: 1, Rounds: 8}
	if g.Consume(Medkit) != 0 || g.Pack[Medkit] != 1 {
		t.Fatal("wasted medicine at full health")
	}
	g.HP = 50
	if g.Consume(Rounds) != 0 || g.Pack[Rounds] != 8 {
		t.Fatal("ate ammunition")
	}
	for _, step := range []struct {
		i    Item
		heal int
	}{{Medkit, 35}, {Rations, 8}, {Bandage, 7}} {
		n := g.Consume(step.i)
		if n != step.heal || g.Log[len(g.Log)-1].Delta != n {
			t.Fatal("wrong heal or log value")
		}
	}
	if g.HP != 100 || g.Pack != (Pack{Bandage: 1, Rounds: 8}) || g.Turn != 1 {
		t.Fatal("bad post-healing state")
	}
}

func TestGroundSpawnsAndExamine(t *testing.T) {
	for seed := range int64(100) {
		g := New(seed)
		d := g.Map.routes(g.Player)
		var kinds [itemCount]bool
		for p, pile := range g.Ground {
			if d[p.Y][p.X] == 0 || p == g.Player || p == g.Exit || g.at(p) != nil || pile == (Pack{}) {
				t.Fatalf("seed %d: invalid drop at %v", seed, p)
			}
			for _, i := range pile.List() {
				kinds[i] = true
			}
		}
		for _, i := range []Item{Carbine, Vest, Medkit, Bandage, Rations, Rounds, RDG1, RDG5} {
			if !kinds[i] {
				t.Fatalf("missing item %d", i)
			}
		}
		g.ToggleExamine()
		g.Cycle()
		if *g.Cursor != g.Player.Add(pt(1, 0)) {
			t.Fatal("examine didn't find nearest item")
		}
		g.ToggleExamine()
		before := g.Pack
		g.Act(Move, pt(1, 0))
		if g.Pack != before || g.Ground[g.Player][Bandage] != 1 {
			t.Fatal("walking over an item should leave it on the ground")
		}
	}
}

func TestShotDamageAtImpact(t *testing.T) {
	g := arena()
	g.Cycle()
	victim := g.Target
	turn := g.Begin(Fire, Point{})
	if victim.HP != 16 || len(g.Log) != 0 {
		t.Fatal("damage before bullet arrived")
	}
	turn.Effect.Delta = -16
	if !turn.Advance() || turn.Effect.Kind != Impact || victim.HP != 0 || g.Log[0].Delta != -16 {
		t.Fatal("impact didn't apply and log damage")
	}
	if g.Target != nil || g.Corpses[victim.Pos.Y][victim.Pos.X] != "Rat" {
		t.Fatal("impact didn't leave a corpse")
	}
}

func TestEquipmentSwap(t *testing.T) {
	g := arena()
	g.ToggleEquip(Carbine)
	if g.Weapon != PM {
		t.Fatal("equipped a weapon outside the pack")
	}
	g.Ground = map[Point]Pack{g.Player: {Carbine: 1, Vest: 1}}
	g.Pickup()
	g.Loaded[PM] = 3
	g.Loaded[Carbine] = 13
	g.ToggleEquip(Carbine)
	g.ToggleEquip(Vest)
	if !g.Equipped(Carbine) || g.Equipped(PM) || !g.Equipped(Vest) || g.Equipped(Jacket) {
		t.Fatal("incorrect equipment slots")
	}
	g.Enemies[0].Pos = pt(24, 10)
	g.illuminate(pt(24, 10), 1, Glow)
	if len(g.Targets()) != 2 {
		t.Fatal("carbine cannot target at 14 tiles")
	}
	g.Target = g.Enemies[0]
	g.ToggleEquip(PM)
	if g.Target != nil || len(g.Targets()) != 1 || g.Loaded[g.Weapon] != 3 {
		t.Fatal("PM should clear a distant target and retain its magazine")
	}
	g.Cycle()
	g.Drop(PM)
	if g.Target != nil || g.Weapon != None || g.Act(Reload, Point{}) || g.Act(Fire, Point{}) || len(g.Targets()) != 0 {
		t.Fatal("drop failed to disarm")
	}
	g.Drop(Vest)
	if g.Armor != None {
		t.Fatal("dropped vest still equipped")
	}
	g.Pickup()
	g.ToggleEquip(PM)
	g.ToggleEquip(Jacket)
	if g.Loaded[PM] != 3 || g.Loaded[Carbine] != 13 || g.Turn != 1 || g.Pack[Rounds] != 4 {
		t.Fatal("gear management changed ammunition or time")
	}
	g.ToggleEquip(Carbine)
	if !g.Act(Reload, Point{}) || g.Loaded[Carbine] != 16 || g.Loaded[PM] != 3 || g.Pack[Rounds] != 1 {
		t.Fatal("reload did not fill just the carbine")
	}
}

func TestIndividualGearLootPreservesMagazine(t *testing.T) {
	g := arena()
	g.Pack[PM], g.Loaded[PM], g.Weapon = 0, 0, None
	p := g.Player
	g.Corpses[p.Y][p.X] = "Bandit"
	g.place(p, PM, 2)
	g.storeMagazine(p, PM, 4)
	g.TakeLootCopy(PM, false)
	if g.Pack[PM] != 1 || g.Loaded[PM] != 0 || g.Ground[p][PM] != 1 || g.GroundLoaded(PM) != 4 {
		t.Fatal("taking the unloaded weapon should leave the loaded weapon behind")
	}
	g.TakeLoot(PM)
	if g.Pack[PM] != 2 || g.Pack[Rounds] != 8 || g.Ground[p][PM] != 0 {
		t.Fatal("taking the loaded weapon should preserve its rounds in reserve")
	}
}

func TestArmorReducesDamage(t *testing.T) {
	damage := func(armor Item) int {
		g := arena()
		g.Enemies = []*Enemy{{Pos: pt(11, 10), HP: 16}}
		g.Armor = armor
		g.Act(Wait, Point{})
		return 100 - g.HP
	}
	bare := damage(None)
	if damage(Jacket) != bare-3 || damage(Vest) != bare-5 {
		t.Fatal("armor protection did not match item stats")
	}
}

func TestFactionRiflesKeepCaliberSpecificReserves(t *testing.T) {
	for _, tc := range []struct {
		faction      Faction
		gun, caliber string
	}{
		{Duty, "AKM-74", "5.45×39mm"},
		{Freedom, "L85A1", "5.56×45mm"},
	} {
		g := NewSandbox(71, tc.faction)
		weapon := g.Weapon
		ammo := weapon.Ammo()
		if weapon.Info().Name != tc.gun || ammo.Info().Caliber != tc.caliber || g.Pack[ammo] < 1 {
			t.Fatalf("wrong %s loadout", tc.faction)
		}
		reserve := g.Pack[ammo]
		g.Pack[Rounds] = 10
		g.Loaded[weapon]--
		if !g.Act(Reload, Point{}) || g.Pack[ammo] != reserve-1 || g.Pack[Rounds] != 10 {
			t.Fatal("reload failed to consume just the compatible ammo")
		}
		g.place(g.Player, weapon, 1)
		g.storeMagazine(g.Player, weapon, 5)
		g.Pickup()
		if g.Pack[ammo] != reserve+4 || g.Pack[Rounds] != 10 {
			t.Fatal("spare magazine went into the wrong reserve")
		}
		g.Drop(ammo)
		if g.Ground[g.Player][ammo] != ammo.Info().AmmoStack {
			t.Fatal("dropping rifle ammo did not preserve its caliber")
		}
	}
}
