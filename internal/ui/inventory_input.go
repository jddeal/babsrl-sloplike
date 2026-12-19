package ui

import "stalkerl/internal/game"

const inventoryPageSize = 13
const inventoryAlphabetSize = 2 * inventoryPageSize

type Inventory struct {
	Mode           InventoryMode
	selected, page int
}

func OpenInventory(mode InventoryMode) Inventory {
	return Inventory{Mode: mode, selected: -1}
}

func inventoryLetter(index int) byte {
	return 'A' + byte(index%inventoryAlphabetSize)
}

func (mode InventoryMode) quickPick() bool {
	return mode == ThrowPicker || mode == EquipPicker || mode == UsePicker || mode == DropPicker
}

// Handle selects a stack or acts on the current selection. It returns the
// amount healed so the app can play the usual health feedback.
func (v *Inventory) Handle(g *game.Game, key string) int {
	list := v.Mode.rows(g)
	pages := max(0, list.total-1)/inventoryPageSize + 1
	switch key {
	case "Escape":
		if v.selected >= 0 && !v.Mode.quickPick() {
			v.selected = -1
		} else {
			*v = Inventory{}
		}
		return 0
	case "Tab", "Shift+Tab":
		if pages > 1 {
			step := 1
			if key == "Shift+Tab" {
				step = -1
			}
			v.page = (v.page + step + pages) % pages
			v.selected = -1
		}
		return 0
	case "ArrowUp", "ArrowDown":
		if list.total > 0 {
			first := v.page * inventoryPageSize
			if v.selected < 0 {
				v.selected = first
				if key == "ArrowUp" {
					v.selected = first + min(inventoryPageSize, list.total-first) - 1
				}
			} else if key == "ArrowUp" {
				v.selected = v.selected - 1
				if v.selected < 0 {
					v.selected = list.total - 1
				}
			} else {
				v.selected = (v.selected + 1) % list.total
			}
			v.page = v.selected / inventoryPageSize
		}
		return 0
	}

	if v.Mode == Carry && (key == "Enter" || (v.selected >= 0 && key == "G")) {
		if g.LootHere() != "" {
			*v = OpenInventory(Loot)
		} else {
			g.Pickup()
			*v = OpenInventory(Carry)
		}
		return 0
	}
	if (v.selected < 0 || v.Mode.quickPick()) && len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z' {
		// Both pages in a group share one alphabet. Larger modded
		// packs get another alphabet every 26 stacks.
		first, offset := v.page/2*inventoryAlphabetSize, int(key[0]-'A')
		if offset < list.total-first {
			index := first + offset
			if v.Mode.quickPick() {
				return v.confirmQuickPick(g, list.at(index))
			} else {
				v.selected, v.page = index, index/inventoryPageSize
			}
		}
		return 0
	}
	if v.selected < 0 || v.selected >= list.total {
		return 0
	}
	entry := list.at(v.selected)
	item := entry.item
	switch v.Mode {
	case Loot:
		if key == "Enter" || key == "G" {
			g.TakeLootCopy(item, entry.copy == 0)
			v.clearSelection(v.Mode.rows(g).total)
		}
	case ThrowPicker, EquipPicker, UsePicker, DropPicker:
		if key == "Enter" {
			return v.confirmQuickPick(g, entry)
		}
	case Carry:
		switch {
		case key == "D":
			g.DropCopy(item, entry.copy == 0)
			if !item.Stackable() || g.Pack[item] == 0 {
				v.clearSelection(v.Mode.rows(g).total)
			}
		case key == "T" && item.Info().ThrowRange > 0:
			g.StartThrowCopy(item, entry.copy == 0)
			*v = Inventory{}
		case key == "E" && item.IsGear():
			entry.equip(g)
			v.selected -= entry.copy
			v.page = v.selected / inventoryPageSize
		case key == "A" || (key == "E" && item.Food()) || (key == "U" && !item.Food()):
			return v.apply(g, item)
		}
	}
	return 0
}

func (entry inventoryRow) equip(g *game.Game) {
	if entry.copy == 0 {
		g.ToggleEquip(entry.item)
	} else {
		g.EquipSpare(entry.item)
	}
}

func (v *Inventory) confirmQuickPick(g *game.Game, entry inventoryRow) int {
	healed := 0
	switch v.Mode {
	case EquipPicker:
		entry.equip(g)
	case ThrowPicker:
		g.StartThrowCopy(entry.item, entry.copy == 0)
	case UsePicker:
		healed = g.Consume(entry.item)
	case DropPicker:
		g.DropCopy(entry.item, entry.copy == 0)
	}
	*v = Inventory{}
	return healed
}

func (v *Inventory) apply(g *game.Game, item game.Item) int {
	healed := g.Consume(item)
	if healed > 0 {
		*v = Inventory{}
	}
	return healed
}

func (v *Inventory) clearSelection(count int) {
	v.selected = -1
	v.page = min(v.page, max(0, count-1)/inventoryPageSize)
}
