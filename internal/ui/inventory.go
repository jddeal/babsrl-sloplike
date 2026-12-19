package ui

import (
	"fmt"
	"image"
	"math"
	"strings"

	"stalkerl/internal/game"
)

func itemColor(i game.Item) ink { return ink(i.Info().Color) }

// The frame sits exactly two map cells inside each edge.
const (
	bagX        = 2 * cw
	bagY        = 2 * ch
	bagRight    = side - bagX
	bagBottom   = logY - bagY
	mid         = side / 2
	bagLeft     = bagX + 24
	bagValue    = mid - 24
	rowStart    = bagY + 101
	rowHeight   = 22
	qtyRight    = bagRight - 24
	statusRight = qtyRight - 52
)

type InventoryMode int

const (
	Closed InventoryMode = iota
	Carry
	Loot
	ThrowPicker
	EquipPicker
	UsePicker
	DropPicker
)

func priorityThrow(item game.Item) bool {
	return item.Info().Landing != ""
}

// The picker and its keyboard handler must agree on the selected row.
func (mode InventoryMode) List(g *game.Game) []game.Item {
	switch mode {
	case Loot:
		return g.Ground[g.Player].List()
	case ThrowPicker:
		var first, other []game.Item
		for _, item := range g.Pack.List() {
			if item.Info().ThrowRange == 0 {
				continue
			}
			if priorityThrow(item) {
				first = append(first, item)
			} else {
				other = append(other, item)
			}
		}
		return append(first, other...)
	case Carry, DropPicker:
		return g.Pack.List()
	case EquipPicker, UsePicker:
		var list []game.Item
		for _, item := range g.Pack.List() {
			if (mode == EquipPicker && item.IsGear()) || (mode == UsePicker && item.Info().Heal > 0) {
				list = append(list, item)
			}
		}
		return list
	}
	return nil
}

type inventoryRow struct {
	item     game.Item
	quantity int
	copy     int
}

type inventoryRows struct {
	pack  game.Pack
	items []game.Item
	total int
}

func (mode InventoryMode) rows(g *game.Game) inventoryRows {
	pack := g.Pack
	if mode == Loot {
		pack = g.Ground[g.Player]
	}
	rows := inventoryRows{pack: pack, items: mode.List(g)}
	for _, item := range rows.items {
		rows.total += min(rows.slots(item), math.MaxInt-rows.total)
	}
	return rows
}

func (rows inventoryRows) slots(item game.Item) int {
	if item.Stackable() {
		return 1
	}
	return rows.pack[item]
}

func (rows inventoryRows) at(index int) inventoryRow {
	for _, item := range rows.items {
		slots := rows.slots(item)
		if index < slots {
			quantity := 1
			if item.Stackable() {
				quantity = rows.pack[item]
			}
			return inventoryRow{item, quantity, index}
		}
		index -= slots
	}
	panic("inventory row out of range")
}

func (r *Renderer) DrawInventory(g *game.Game, inventory Inventory) {
	mode, selected := inventory.Mode, inventory.selected
	looting := mode == Loot
	window := image.Rect(bagX, bagY, bagRight, bagBottom)
	r.hideShimmer(window)
	r.fill(bagX, bagY, window.Dx(), window.Dy(), bg)
	r.fill(bagX+3, bagY+3, window.Dx()-6, window.Dy()-6, line)
	r.fill(bagX+4, bagY+4, mid-bagX-4, window.Dy()-8, 0x101819)
	r.fill(mid, bagY+4, bagRight-mid-4, window.Dy()-8, panel)
	r.fill(bagX+4, bagY+4, mid-bagX-4, 46, soft)
	r.fill(mid, bagY+4, bagRight-mid-4, 46, 0x233532)

	r.text(bagLeft, 67, 20, white, "ITEM DETAILS")
	header, sub := "INVENTORY", "CARRIED"
	switch mode {
	case ThrowPicker:
		header, sub = "THROW WHAT?", "THROWABLES"
	case EquipPicker:
		header, sub = "EQUIP WHAT?", "GEAR"
	case UsePicker:
		header, sub = "APPLY WHAT?", "FOOD AND MEDICINE"
	case DropPicker:
		header, sub = "DROP WHAT?", "CARRIED"
	}
	if looting {
		header, sub = strings.ToUpper(g.LootHere()), "LOOT"
	}
	r.text(mid+20, 67, 20, gold, header)
	list := mode.rows(g)
	hasSelection := selected >= 0 && selected < list.total
	if hasSelection && !mode.quickPick() {
		r.right(bagRight-20, 67, 16, dim, "[Esc] Choose another")
	} else {
		r.right(bagRight-20, 67, 16, dim, "[Esc] Close")
	}
	first := min(inventory.page*inventoryPageSize, list.total)
	last := first + min(inventoryPageSize, list.total-first)
	if list.total > inventoryPageSize {
		sub += fmt.Sprintf("  %d-%d / %d", first+1, last, list.total)
	}
	r.text(mid+20, 108, 14, dim, sub)
	r.right(statusRight, 108, 14, dim, "STATUS")
	r.right(qtyRight, 108, 14, dim, "QTY")

	for row := range last - first {
		entry := list.at(first + row)
		item := entry.item
		y := rowStart + row*rowHeight
		fg, c, b := white, itemColor(item), ink(0x192423)
		status, mark := "", dim
		if mode == ThrowPicker && priorityThrow(item) {
			fg, b, mark = cyan, 0x1a3735, cyan
		}
		if entry.copy > 0 {
			status = "Spare"
		} else if !looting && g.Equipped(item) {
			status, mark = "Equipped", green
		}
		if row+first == selected {
			fg, c, b, mark = bg, bg, gold, bg
		}
		r.fill(mid+14, y-10, bagRight-mid-28, 20, b)
		r.text(mid+23, y, 16, fg, string(inventoryLetter(first+row)))
		r.text(mid+48, y, 18, c, item.Info().Glyph)
		r.text(mid+74, y, 18, fg, r.fitText(18, statusRight-94-(mid+74), item.Info().Name))
		r.right(statusRight, y, 16, mark, status)
		r.right(qtyRight, y, 16, fg, fmt.Sprint(entry.quantity))
	}
	if list.total > 0 {
		if mode.quickPick() {
			r.text(mid+20, 428, 16, dim, "Letter or Up / Down + Enter")
		} else if !hasSelection {
			r.text(mid+20, 428, 16, dim, "Letter or Up / Down")
		}
		if list.total > inventoryPageSize {
			r.right(bagRight-20, 428, 16, dim, "[Tab] Next page")
		}
	}
	if !hasSelection && list.total > 0 {
		hint := "Choose an item to see its actions"
		switch mode {
		case ThrowPicker:
			hint = "Choose an item to aim"
		case EquipPicker:
			hint = "Choose gear to equip or unequip"
		case UsePicker:
			hint = "Choose food or medicine"
		case DropPicker:
			hint = "Choose an item to drop"
		}
		r.text(bagLeft, 141, 20, dim, hint)
	}
	r.fill(mid, 448, bagRight-mid-4, 36, soft)
	if mode == EquipPicker || mode == UsePicker || mode == DropPicker {
		if list.total == 0 {
			msg := "Nothing to drop."
			switch mode {
			case EquipPicker:
				msg = "No gear to equip."
			case UsePicker:
				msg = "No food or medicine."
			}
			r.text(mid+20, 141, 18, dim, msg)
			return
		}
		if hasSelection {
			r.itemDetails(g, list.at(selected), mode)
		}
		return
	}
	if mode == ThrowPicker {
		r.text(mid+20, 465, 18, white, "AIM A THROW")
		if list.total == 0 {
			r.text(mid+20, 141, 18, dim, "Nothing to throw.")
			return
		}
		r.text(mid+20, 506, 16, dim, "[Keypad] Aim")
		r.text(mid+20, 538, 16, dim, "[Tab] Cycle enemies")
		r.text(mid+20, 570, 16, dim, "[Enter] Throw for one turn")
		r.text(mid+20, 602, 16, dim, "[Esc] Cancel for free")
		if hasSelection {
			r.itemDetails(g, list.at(selected), mode)
		}
		return
	}
	if looting {
		r.text(mid+20, 465, 18, white, "YOUR PACK")
		r.text(mid+20, 506, 16, dim, "Bandit patches")
		r.right(bagRight-24, 506, 18, gold, fmt.Sprint(g.Pack[game.BanditBadge]))
		r.text(mid+20, 538, 16, dim, "Reserve rounds")
		r.right(bagRight-24, 538, 18, white, fmt.Sprint(g.Pack[g.Weapon.Ammo()]))
		if list.total == 0 {
			r.text(mid+20, 141, 18, dim, "Nothing left to take.")
			r.text(bagLeft, 145, 20, dim, "Searched")
			return
		}
		if !hasSelection {
			return
		}
		item := list.at(selected).item
		if item != game.BanditBadge && item != g.Weapon.Ammo() {
			r.text(mid+20, 570, 16, dim, item.Info().Name)
			r.right(bagRight-24, 570, 18, white, fmt.Sprint(g.Pack[item]))
		}
		r.itemDetails(g, list.at(selected), mode)
		return
	}
	r.text(mid+20, 465, 18, white, "ON THE GROUND")
	pile := g.Ground[g.Player]
	if pile == (game.Pack{}) {
		r.text(mid+20, 513, 16, dim, "Nothing at your feet.")
	} else {
		action := "[Enter] Pick up all"
		if g.LootHere() != "" {
			action = "[Enter] Search"
		}
		r.right(bagRight-20, 465, 16, gold, action)
		ground := Loot.rows(g)
		w := bagRight - mid
		if ground.total > 10 {
			w /= 2
		}
		for row := range min(20, ground.total) {
			entry := ground.at(row)
			item := entry.item
			x, y := mid+(row/10)*w, 497+(row%10)*18
			if row == 19 && ground.total > 20 {
				r.text(x+16, y, 16, dim, fmt.Sprintf("+%d more", ground.total-row))
				break
			}
			r.text(x+16, y, 16, itemColor(item), item.Info().Glyph)
			r.text(x+38, y, 16, white, r.fitText(16, w-90, item.Info().Name))
			r.right(x+w-16, y, 16, white, fmt.Sprint(entry.quantity))
		}
	}
	if list.total == 0 {
		r.text(bagLeft, 141, 20, dim, "No carried items")
		r.text(mid+20, 141, 18, dim, "Your pack is empty.")
		return
	}
	if hasSelection {
		r.itemDetails(g, list.at(selected), mode)
	}
}

func (r *Renderer) itemDetails(g *game.Game, entry inventoryRow, mode InventoryMode) {
	item := entry.item
	looting := mode == Loot
	count, loaded := entry.quantity, 0
	if entry.copy == 0 {
		loaded = g.Loaded[item]
	}
	if looting {
		loaded = 0
		if entry.copy == 0 {
			loaded = g.GroundLoaded(item)
		}
	}
	equipped := r.drawItemCard(g, item, count, loaded, 0)
	info := item.Info()
	r.fill(bagX+4, 544, mid-bagX-4, 36, soft)
	r.text(bagLeft, 561, 18, white, "ACTIONS")
	if equipped != game.None {
		r.right(bagValue, 561, 16, dim, "vs "+equipped.Info().Name)
	}
	if looting {
		r.text(bagLeft, 609, 18, gold, fmt.Sprintf("[G / Enter] Take x%d", count))
		return
	}
	if mode == ThrowPicker {
		r.text(bagLeft, 607, 18, gold, "[Enter] Aim throw")
		if entry.copy == 0 && g.Equipped(item) {
			r.text(bagLeft, 646, 16, red, "Throwing will unequip this item.")
		}
		return
	}
	if mode == EquipPicker {
		action := "[Enter] Equip"
		if entry.copy == 0 && g.Equipped(item) {
			action = "[Enter] Unequip"
		}
		r.text(bagLeft, 607, 18, gold, action)
		return
	}
	if mode == UsePicker {
		action := "[A / Enter] Apply"
		if item.Food() {
			action = "[A / Enter] Eat"
		}
		r.text(bagLeft, 607, 18, gold, action)
		if g.HP == 100 {
			r.right(bagValue, 607, 16, dim, "Full health")
		}
		return
	}
	drop := "Drop one"
	if item.IsGear() {
		drop = "Drop"
	} else if info.AmmoStack > 0 {
		drop = fmt.Sprintf("Drop %d rounds", min(count, info.AmmoStack))
	}
	if mode == DropPicker {
		r.text(bagLeft, 607, 18, gold, "[Enter] "+drop)
		return
	}
	switch {
	case item.IsGear():
		equip := "[E] Equip"
		if entry.copy == 0 && g.Equipped(item) {
			equip = "[E] Unequip"
		}
		r.text(bagLeft, 607, 18, gold, equip)
	case info.Heal > 0:
		action := "[A] Apply"
		if item.Food() {
			action = "[A] Eat"
		}
		r.text(bagLeft, 607, 18, gold, action)
		if g.HP == 100 {
			r.right(bagValue, 607, 16, dim, "Full health")
		}
	case item == game.BanditBadge:
		r.text(bagLeft, 607, 16, dim, "Carried bandit patches count toward score.")
	case info.Landing == "light":
		r.text(bagLeft, 607, 16, dim, "Lights on landing")
	case info.Landing == "blast" || info.Landing == "smoke":
		r.text(bagLeft, 607, 16, dim, "Detonates on landing")
	}
	r.text(bagLeft, 646, 18, gold, "[D] "+drop)
	if info.ThrowRange > 0 {
		r.right(bagValue, 646, 18, gold, "[T] Throw")
	}
}

func (r *Renderer) drawItemCard(g *game.Game, item game.Item, count, loaded, offset int) game.Item {
	info := item.Info()
	r.right(bagValue+offset, 67, 16, ink(info.Color), info.Category)
	r.drawPortrait(info.Appearance, offset)
	r.text(bagLeft+offset, 294, 22, white, info.Name)
	descriptionLines := r.drawDescription(bagLeft+offset, 326, info.Description)

	equipped := game.None
	if item != g.Weapon && info.Magazine > 0 {
		equipped = g.Weapon
	}
	if info.Melee && item != g.MeleeWeapon() {
		equipped = g.MeleeWeapon()
	}
	if item != g.Armor && info.Protection > 0 {
		equipped = g.Armor
	}
	if item != g.Head && info.Vision > 0 {
		equipped = g.Head
	}
	comp := equipped.Info()
	y := 375 + 16*max(0, descriptionLines-2)
	row := func(label, value string, diff float64) {
		r.text(bagLeft+offset, y, 16, dim, label)
		x := bagValue + offset
		if diff != 0 && equipped != game.None {
			color := green
			if diff < 0 {
				color = red
			}
			r.right(x, y, 18, color, fmt.Sprintf("%+g", diff))
			x -= 56
		}
		r.right(x, y, 18, white, value)
		y += 20
	}
	stat := func(label string, value, base int) { row(label, fmt.Sprint(value), float64(value-base)) }
	switch {
	case info.Magazine > 0:
		stat("LOADED", loaded, g.Loaded[equipped])
		stat("CAPACITY", info.Magazine, comp.Magazine)
		stat("RANGE", info.Range, comp.Range)
		stat("BASE ACCURACY", info.Accuracy, comp.Accuracy)
		stat("MIN DAMAGE", info.MinDamage, comp.MinDamage)
		stat("MAX DAMAGE", info.MaxDamage, comp.MaxDamage)
	case info.Melee:
		stat("ACCURACY", info.Accuracy, comp.Accuracy)
		stat("MIN DAMAGE", info.MinDamage, comp.MinDamage)
		stat("MAX DAMAGE", info.MaxDamage, comp.MaxDamage)
	case info.Protection > 0:
		stat("DAMAGE BLOCKED", info.Protection, comp.Protection)
		after := func(label string, damage int) {
			stat(label, max(0, g.HP-max(0, damage-info.Protection)), max(0, g.HP-max(0, damage-comp.Protection)))
		}
		after("HP AFTER PHYSICAL HIT", game.MaxEnemyDamage("physical"))
		if damage := game.MaxEnemyDamage("melee"); damage > 0 {
			after("HP AFTER MELEE HIT", damage)
		}
		after("HP AFTER MAX SHOT", game.MaxEnemyDamage("ranged"))
	case info.Vision > 0:
		sight := g.SightRangeWith(item)
		row("SIGHT RANGE", fmt.Sprintf("%g tiles", sight), sight-g.SightRangeWith(g.Head))
		row("BASE SIGHT", fmt.Sprintf("%g tiles", g.SightRangeWith(game.None)), 0)
		row("SLOT", "Head", 0)
	case info.Landing == "light":
		row("LIGHT RADIUS", fmt.Sprintf("%d tiles", info.EffectRadius), 0)
		row("DURATION", fmt.Sprintf("%d turns", info.EffectDuration), 0)
	case item == game.BanditBadge:
		row("VALUE", "1 point each", 0)
		row("STACK VALUE", fmt.Sprint(count), 0)
		row("CARRIED SCORE", fmt.Sprint(g.Pack[item]), 0)
	case item.FactionPatch() != "":
		row("FACTION", item.FactionPatch(), 0)
		row("QUANTITY", fmt.Sprint(count), 0)
	case info.AmmoStack > 0:
		row("ROUNDS", fmt.Sprint(count), 0)
		row("CALIBER", info.Caliber, 0)
		if cap := g.Weapon.Info().Magazine; cap > 0 && g.Weapon.Ammo() == item {
			row("FULL MAGAZINES", fmt.Sprint(count/cap), 0)
		}
	case info.Landing == "smoke":
		row("MAX RADIUS", fmt.Sprintf("%d tiles", info.EffectRadius), 0)
		row("DURATION", fmt.Sprintf("%d turns", info.EffectDuration), 0)
		row("GROWTH", fmt.Sprintf("%d turns", info.EffectRadius), 0)
	case info.Landing == "blast":
		row("RADIUS", fmt.Sprintf("%d tiles", info.EffectRadius), 0)
		row("CENTER DAMAGE", fmt.Sprint(info.BlastDamage(0)), 0)
		row("EDGE DAMAGE", fmt.Sprint(info.BlastDamage(info.EffectRadius)), 0)
	default:
		row("HEALING", fmt.Sprintf("+%d HP", info.Heal), 0)
		row("HEALING NOW", fmt.Sprintf("+%d HP", min(info.Heal, 100-g.HP)), 0)
		row("STACK HEALING", fmt.Sprintf("+%d HP", count*info.Heal), 0)
	}
	stat("THROW RANGE", info.ThrowRange, comp.ThrowRange)
	if info.ImpactDamage > 0 {
		stat("THROWN DAMAGE", info.ImpactDamage, comp.ImpactDamage)
	}

	return equipped
}
