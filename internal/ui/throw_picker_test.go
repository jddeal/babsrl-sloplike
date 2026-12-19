package ui

import (
	"slices"
	"testing"

	"stalkerl/internal/game"
)

func TestEquipAndUsePickers(t *testing.T) {
	g := game.New(497)
	g.Pack[game.NVGs] = 1
	r := New()
	r.Draw(g, false, game.Effect{})
	for _, test := range []struct {
		mode InventoryMode
		want []game.Item
	}{
		{EquipPicker, []game.Item{game.PM, game.Jacket, game.NVGs}},
		{UsePicker, []game.Item{game.Medkit, game.Bandage, game.Rations}},
	} {
		if got := test.mode.List(g); !slices.Equal(got, test.want) {
			t.Fatalf("picker %d lists %v, want %v", test.mode, got, test.want)
		}
		for selected := range test.want {
			r.DrawInventory(g, Inventory{Mode: test.mode, selected: selected})
		}
	}
	g.Pack = game.Pack{}
	r.DrawInventory(g, Inventory{Mode: EquipPicker, selected: 0})
	r.DrawInventory(g, Inventory{Mode: UsePicker, selected: 0})
}

func TestThrowPicker(t *testing.T) {
	g := game.New(497)
	pack := g.Pack
	list := ThrowPicker.List(g)
	want := []game.Item{game.RDG1, game.RDG5, game.ChemLight, game.PM, game.Jacket, game.Medkit, game.Bandage, game.Rations, game.Rounds}
	if !slices.Equal(list, want) {
		t.Fatalf("unexpected throw order %v", list)
	}
	r := New()
	r.Draw(g, false, game.Effect{})
	r.DrawInventory(g, Inventory{Mode: ThrowPicker, selected: 3})
	rowColor := func(i int) ink {
		c := r.RGBAAt(mid+18, rowStart+rowHeight*i)
		return ink(c.R)<<16 | ink(c.G)<<8 | ink(c.B)
	}
	if rowColor(0) != rowColor(1) || rowColor(1) != rowColor(2) || rowColor(0) == rowColor(4) || rowColor(3) != gold {
		t.Fatal("expected highlighted grenades and chem light, gold selection and ordinary gear below")
	}
	if g.Pack != pack || g.Turn != 1 || g.Throwing != game.None || g.Cursor != nil {
		t.Fatal("browsing spent a turn, selected an item or modified inventory")
	}
	g.Pack = game.Pack{game.NVGs: 1, game.Bandage: 2}
	if !slices.Equal(ThrowPicker.List(g), g.Pack.List()) {
		t.Fatal("ordinary items must remain available when specials run out")
	}
	g.Pack = game.Pack{}
	r.DrawInventory(g, Inventory{Mode: ThrowPicker, selected: 0})
}
