package ui

import (
	"image"
	"testing"

	"stalkerl/internal/game"
)

func TestInventoryLettersSelectBeforeActing(t *testing.T) {
	g := openField()
	g.Pack = game.Pack{game.PM: 1, game.Jacket: 1, game.Medkit: 1, game.Bandage: 1, game.Rations: 1}
	g.HP = 50
	inv := OpenInventory(Carry)
	inv.Handle(g, "D")
	if inv.selected != 3 || g.Pack[game.Bandage] != 1 {
		t.Fatal("D should select the fourth stack while browsing")
	}
	inv.Handle(g, "D")
	if inv.selected != -1 || g.Pack[game.Bandage] != 0 || g.Ground[g.Player][game.Bandage] != 1 {
		t.Fatal("D should drop the selected stack and return to letter selection")
	}
	inv.Handle(g, "D")
	if healed := inv.Handle(g, "A"); healed != game.Rations.Info().Heal || inv.Mode != Closed {
		t.Fatal("A should eat the selected food")
	}

	inv = OpenInventory(Carry)
	inv.Handle(g, "B")
	inv.Handle(g, "E")
	if g.Equipped(game.Jacket) || inv.Mode != Carry {
		t.Fatal("E should unequip the selected jacket and keep the inventory open")
	}
	inv.Handle(g, "Escape")
	if inv.Mode != Carry || inv.selected != -1 {
		t.Fatal("Escape should return to letter selection")
	}
	inv.Handle(g, "Escape")
	if inv.Mode != Closed || g.Turn != 1 {
		t.Fatal("leaving the inventory should be free")
	}
}

func TestThrowPickerAimsByLetterOrEnter(t *testing.T) {
	for _, tt := range []struct {
		name, confirm string
		navigate      bool
		want          game.Item
	}{
		{name: "letter", confirm: "A", want: game.RDG5},
		{name: "enter after browsing", confirm: "Enter", navigate: true, want: game.RDG5},
		{name: "letter after browsing", confirm: "B", navigate: true, want: game.PM},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := openField()
			g.Pack = game.Pack{game.PM: 1, game.RDG5: 1}
			inv := OpenInventory(ThrowPicker)
			if tt.navigate {
				inv.Handle(g, "ArrowDown")
				if inv.selected != 0 || g.Throwing != game.None {
					t.Fatal("browsing should highlight the first item")
				}
			}
			inv.Handle(g, tt.confirm)
			if inv.Mode != Closed || g.Throwing != tt.want || g.Cursor == nil || g.Turn != 1 || g.Pack[tt.want] != 1 {
				t.Fatal("confirming an item should return to the map and aim for free")
			}
			offset := image.Pt(1, 0)
			g.Look(offset)
			turn := g.Begin(game.Throw, game.Point{})
			if turn == nil || turn.Effect.Kind != game.Toss || turn.Effect.To != g.Player.Add(offset) || g.Pack[tt.want] != 0 {
				t.Fatal("confirming a landing spot should throw the chosen item")
			}
		})
	}
}

func TestInventoryLettersInLoot(t *testing.T) {
	g := openField()
	g.Corpses[g.Player.Y][g.Player.X] = "Bandit"
	g.Ground[g.Player] = game.Pack{game.Rounds: 8, game.BanditBadge: 1}
	inv := OpenInventory(Carry)
	inv.Handle(g, "Enter")
	inv.Handle(g, "B")
	inv.Handle(g, "G")
	if inv.Mode != Loot || inv.selected != -1 || g.Pack[game.BanditBadge] != 1 || g.Ground[g.Player][game.Rounds] != 8 {
		t.Fatal("taking selected loot should leave the other stacks in place")
	}
}

func TestStashUsesLootPicker(t *testing.T) {
	g := openField()
	g.Map[g.Player.Y][g.Player.X] = game.Stash
	g.Ground[g.Player] = game.Pack{game.Medkit: 2}
	count := g.Pack[game.Medkit]
	inv := OpenInventory(Carry)
	inv.Handle(g, "Enter")
	inv.Handle(g, "A")
	inv.Handle(g, "Enter")
	if inv.Mode != Loot || g.Pack[game.Medkit] != count+2 || g.Ground[g.Player][game.Medkit] != 0 {
		t.Fatal("the stash should open into loot selection and transfer the chosen stack")
	}
}

func TestEquipPickerEquipsByLetterOrEnter(t *testing.T) {
	g := openField()
	g.Pack = game.Pack{game.PM: 1, game.Carbine: 1, game.Jacket: 1, game.Vest: 1, game.Headlamp: 1}
	inv := OpenInventory(EquipPicker)
	inv.Handle(g, "ArrowDown")
	if inv.selected != 0 || g.Head != game.None {
		t.Fatal("browsing gear should only highlight a row")
	}
	inv.Handle(g, "E")
	if inv.Mode != Closed || g.Head != game.Headlamp {
		t.Fatal("the fifth letter should equip that item and return to the map")
	}
	inv = OpenInventory(EquipPicker)
	inv.Handle(g, "ArrowUp")
	inv.Handle(g, "Enter")
	if inv.Mode != Closed || g.Head != game.None || g.Turn != 1 {
		t.Fatal("confirming the equipped item should unequip it for free")
	}
}

func TestApplyPickerReturnsToMapAfterChoosingLetter(t *testing.T) {
	g := openField()
	g.Pack = game.Pack{game.Medkit: 2, game.Rounds: 16}
	g.HP = 50
	inv := OpenInventory(UsePicker)
	if healed := inv.Handle(g, "A"); healed != game.Medkit.Info().Heal || inv.Mode != Closed ||
		g.Pack[game.Medkit] != 1 || g.Turn != 1 {
		t.Fatal("a letter should apply the item and return to the map for free")
	}
	g.HP = 100
	inv = OpenInventory(UsePicker)
	if healed := inv.Handle(g, "A"); healed != 0 || inv.Mode != Closed || g.Pack[game.Medkit] != 1 {
		t.Fatal("at full health the picker should close and keep the item")
	}
}

func TestDropPickerByLetterOrEnter(t *testing.T) {
	for _, keys := range [][]string{{"B"}, {"ArrowUp", "Enter"}} {
		g := openField()
		g.Pack = game.Pack{game.PM: 1, game.Rounds: 16}
		inv := OpenInventory(DropPicker)
		for _, key := range keys {
			inv.Handle(g, key)
		}
		if inv.Mode != Closed || g.Pack[game.Rounds] != 8 || g.Ground[g.Player][game.Rounds] != 8 ||
			!g.Equipped(game.PM) || g.Turn != 1 {
			t.Fatalf("%v should drop one ammo stack and return to the map for free", keys)
		}
	}
}

func TestInventoryListsGearCopiesAndSupplyStacks(t *testing.T) {
	g := openField()
	g.Pack = game.Pack{game.PM: 2, game.Jacket: 2, game.Medkit: 3, game.Rounds: 16, game.RDG5: 2}
	rows := Carry.rows(g)
	if rows.total != 7 || rows.at(0) != (inventoryRow{game.PM, 1, 0}) ||
		rows.at(1) != (inventoryRow{game.PM, 1, 1}) || rows.at(2) != (inventoryRow{game.Jacket, 1, 0}) ||
		rows.at(3) != (inventoryRow{game.Jacket, 1, 1}) || rows.at(4).quantity != 3 ||
		rows.at(5).quantity != 16 || rows.at(6).quantity != 2 {
		t.Fatalf("wrong item rows: %+v", rows)
	}
	g.Loaded[game.PM] = 3
	inv := OpenInventory(Carry)
	inv.Handle(g, "B")
	inv.Handle(g, "D")
	if !g.Equipped(game.PM) || g.Loaded[game.PM] != 3 || g.GroundLoaded(game.PM) != 0 {
		t.Fatal("dropping the spare weapon should keep the equipped weapon and its rounds")
	}
	inv.Handle(g, "A")
	inv.Handle(g, "D")
	if g.Equipped(game.PM) || g.Pack[game.PM] != 0 || g.GroundLoaded(game.PM) != 3 {
		t.Fatal("dropping the primary weapon should move its rounds to the ground")
	}
}

func TestThrowPickerUsesTheChosenWeaponCopy(t *testing.T) {
	for _, key := range []string{"A", "B"} {
		g := openField()
		g.Pack = game.Pack{game.PM: 2}
		g.Loaded[game.PM] = 3
		inv := OpenInventory(ThrowPicker)
		inv.Handle(g, key)
		p := g.Player.Add(image.Pt(1, 0))
		g.Look(image.Pt(1, 0))
		if !g.Act(game.Throw, game.Point{}) || g.Pack[game.PM] != 1 {
			t.Fatal("throw should spend one copy")
		}
		if key == "A" {
			if g.Equipped(game.PM) || g.GroundLoadedAt(p, game.PM) != 3 {
				t.Fatal("throwing the equipped copy should throw its magazine too")
			}
		} else if !g.Equipped(game.PM) || g.Loaded[game.PM] != 3 || g.GroundLoadedAt(p, game.PM) != 0 {
			t.Fatal("throwing the spare should leave the equipped weapon loaded")
		}
	}
}

func TestInventoryLettersAcrossPages(t *testing.T) {
	g := openField()
	for i := 1; i <= 30; i++ {
		g.Pack[i] = 1
	}
	inv := OpenInventory(Carry)
	inv.Handle(g, "Z")
	if inv.selected != 25 || inv.page != 1 || inventoryLetter(inv.selected) != 'Z' {
		t.Fatal("letters should reach both pages of the active alphabet")
	}
	inv.Handle(g, "Tab")
	inv.Handle(g, "A")
	if inv.selected != 26 || inv.page != 2 || inventoryLetter(inv.selected) != 'A' {
		t.Fatal("the next group should give overflow stacks their own alphabet")
	}
	inv.Handle(g, "Shift+Tab")
	if inv.page != 1 || inv.selected != -1 {
		t.Fatal("paging back should return to letter selection")
	}
}
