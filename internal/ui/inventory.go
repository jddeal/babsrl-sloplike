package ui

import (
	"fmt"
	"image"
	"strings"

	"stalkerl/internal/game"
)

type itemCard struct {
	category, description, art string
	color                      ink
}

var cards = map[game.Item]itemCard{
	game.Headlamp: {"OPTICS", "A canvas headband and a wide lamp.\nEquip to see seven tiles in the dark.", `
       .-----------------.
     .'  _______________  '.
    /  .'               '.  \
   |  /      _______      \  |
   | |     .'  ___  '.     | |
   |==|===/  .'   '.  \===|==|
   |__|___| (   *   ) |___|__|
          \  '.___.'  /
           '._______.'`, gold},
	game.NVGs: {"OPTICS", "Night vision goggles. Green phosphor\nreveals detail up to ten tiles away.", `
        ____       ____
       /____\_____/____\
      | [__] |+++| [__] |
     .-------.---.-------.
    /  .---.  \ /  .---.  \
   |  / .-. \  |  / .-. \  |
   |  \ '-' /  |  \ '-' /  |
    \  '---'  / \  '---'  /
     '-------'   '-------'`, green},
	game.ChemLight: {"LIGHT", "A sealed glow stick. Throw it into\nthe dark to light the landing site.", `
         __
        /  )
       |  /
      .----.
      |====|
      | :: |
      | :: |
      | :: |
      | :: |
      | :: |
      |____|`, 0x99f5bf},

	game.Meat: {"FOOD", "A scrap of mutant meat. A small meal\nwhen your tins run out.", `
        .--.__
      .'  .-. '---.
     /   (   )    |
    |  .  '-'  .  /
     \_   _____.-'
       '-/  /
        /  /
      _(  /
     (  \/
      '._)`, 0xf19980},
	game.BanditBadge: {"CURRENCY", "A bandit's faction patch. Each badge\nyou carry is worth one point.", `
     .-------------.
     |  /-------\  |
     | |  _   _  | |
     | | (_) (_) | |
      \ \   ^   / /
       \ |[===]| /
        \ '---' /
         \_____/
          BANDIT`, gold},
	game.RDG1: {"SMOKE", "Blocks sight for both sides. Spreads,\nlingers, then thins and clears.", `
          ___
     ____/___\___
    /____________\
    |            |
    |   RDG-1    |
    |=========== |
    |   SMOKE    |
    |____________|
    '------------'`, cyan},
	game.RDG5: {"BLAST", "Shatters wood, ignites dry terrain\nand destroys loose items in range.", `
        _____  __
       |_____|(  )
      __|___|__''
    .'         '.
   /    RDG-5    \
   |=============|
   |    BLAST    |
    \           /
     '---------'`, 0xff9776},

	game.PM: {"WEAPON", "A compact 9x18mm sidearm. Hits harder\nthan the carbine at short range.", `
      _                  _
    _/ |________________| |_
   / ///    P M     ________|
  |_________________________|
    /: : : / \ )  /
   /: : : /'-----'
  /: : : /
 /______/
 '------'`, 0xb0c4c1},
	game.Carbine: {"WEAPON", "9x18mm. [M] Single or 3-round burst.\nRecoil costs 10 points per extra shot.", `
              ___        _
     ________/___\______|_|____
 ___/   |||  MK-9  [======]____|==-
|  ____/___________/--------'
| /     /##/(_)|   |
|/     /##/    |   |
       '--'    |___|`, 0xb0c4c1},
	game.Jacket: {"ARMOR", "A canvas field jacket with a padded\nlining. Light protection against hits.", `
          ___    ___
       __/   \__/   \__
     .'  \   /||\   /  '.
    /     '--'|| '--'    \
   /    | ___ || ___ |    \
  |     ||___|||___| |     |
  |    /|     ||     |\    |
  |   | | /|  ||  |\ | |   |
  |___| |     ||     | |___|
        |_____||_____|`, 0x9ebc86},
	game.Vest: {"ARMOR", "A reinforced vest with overlapping\nplates and stitched utility pouches.", `
      ____        ____
     |====|      |====|
     |    \______/    |
     |  ____________  |
     | |____________| |
    [|________________|]
     |  ___  ___  ___ |
     | |===||===||===||
    [| |___||___||___||]
     |________________|`, 0x9ebc86},

	game.Medkit: {"MEDICAL", "A hard case of field dressings and\nemergency medical supplies.", `
          .--------.
       ___|________|___
    .-'_______________ '-.
   /___________________\  \
   |  [=]         [=]  |  |
   |        ###        |  |
   |      #######      |  |
   |        ###        |  |
   |                   |  |
   |____FIRST__AID_____| /
   '-------------------'`, green},
	game.Bandage: {"MEDICAL", "A sterile roll of gauze sealed in\nwaxed paper. Good for small wounds.", `
           __________
        .-'          '-.
       /     ______     \
      |    .' .--. '.    |
      |    | (____) |    |
      |\   '.______.'   /|
      | '-.__________.-' |
      |  \\\\\\\\\\\\\\  |______
       \  \\\\\\\\\\\\\  \      '.
        '-.____________.-'\_______\`, cyan},
	game.Rations: {"FOOD", "A tin of pork stew. The label is\nfaded, but the seal is intact.", `
        .---------------.
     .-'    (==)_____    '-.
    (_______________________)
    |=======================|
    |     *  *  *  *  *     |
    |    P O R K   325g     |
    |       S T E W         |
    |-----------------------|
    | ||| | |||| || | | ||  |
    '======================='`, gold},
	game.Rounds: {"AMMUNITION", "Loose 9x18mm cartridges. Reloading\ndraws directly from this reserve.", `
        ______________________
       /  9 x 1 8    M M     /|
      /_____________________/ |
      |        ____         | |
      |   PM  |____|  9 mm  | /
      |_____________________|/
             _    _    _
            / \  / \  / \
            |=|  |=|  |=|
            | |  | |  | |
            '-'  '-'  '-'`, 0xf1ab73},
}

func itemColor(i game.Item) ink { return cards[i].color }

// The frame sits exactly two map cells inside each edge.
const (
	bagX      = 2 * cw
	bagY      = 2 * ch
	bagRight  = side - bagX
	bagBottom = logY - bagY
	mid       = side / 2
	bagLeft   = bagX + 24
	bagValue  = mid - 24
	rowStart  = bagY + 101
	rowHeight = 24
)

type InventoryMode int

const (
	Closed InventoryMode = iota
	Carry
	Loot
	ThrowPicker
	EquipPicker
	UsePicker
)

func priorityThrow(item game.Item) bool {
	return item == game.RDG1 || item == game.RDG5 || item == game.ChemLight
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
	case Carry:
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

func (r *Renderer) DrawInventory(g *game.Game, selected int, mode InventoryMode) {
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
	pack, header, sub := g.Pack, "INVENTORY", "CARRIED"
	switch mode {
	case ThrowPicker:
		header, sub = "THROW WHAT?", "THROWABLES"
	case EquipPicker:
		header, sub = "EQUIP WHAT?", "GEAR"
	case UsePicker:
		header, sub = "USE WHAT?", "FOOD AND MEDICINE"
	}
	if looting {
		pack, header, sub = g.Ground[g.Player], strings.ToUpper(g.CorpseHere())+" CORPSE", "LOOT"
	}
	r.text(mid+20, 67, 20, gold, header)
	r.right(bagRight-20, 67, 16, dim, "[I / Esc] Close")
	list := mode.List(g)
	const pageSize = 12
	first := max(0, selected-pageSize+1)
	last := min(first+pageSize, len(list))
	if len(list) > pageSize {
		sub += fmt.Sprintf("  %d-%d / %d", first+1, last, len(list))
	}
	r.text(mid+20, 108, 14, dim, sub)
	r.right(bagRight-20, 108, 14, dim, "STATUS / QTY")

	for row, item := range list[first:last] {
		y := rowStart + row*rowHeight
		fg, c, b := white, itemColor(item), ink(0x192423)
		qty, mark := fmt.Sprint(pack[item]), white
		if mode == ThrowPicker && priorityThrow(item) {
			fg, b, mark = cyan, 0x1a3735, cyan
		}
		if !looting && g.Equipped(item) {
			qty, mark = "EQUIPPED", green
			if pack[item] > 1 {
				qty += fmt.Sprintf(" x%d", pack[item])
			}
		}
		if row+first == selected {
			fg, c, b, mark = bg, bg, gold, bg
		}
		r.fill(mid+14, y-11, bagRight-mid-28, 22, b)
		if row+first == selected {
			r.text(mid+24, y, 18, fg, ">")
		}
		r.text(mid+44, y, 18, c, item.Info().Glyph)
		r.text(mid+74, y, 18, fg, item.Info().Name)
		r.right(bagRight-25, y, 16, mark, qty)
	}
	r.text(mid+20, 428, 16, dim, "[Up / Down] Select item")
	r.fill(mid, 448, bagRight-mid-4, 36, soft)
	if mode == EquipPicker || mode == UsePicker {
		if len(list) == 0 {
			msg := "No gear to equip."
			if mode == UsePicker {
				msg = "No food or medicine."
			}
			r.text(mid+20, 141, 18, dim, msg)
			return
		}
		r.itemDetails(g, list[selected], mode)
		return
	}
	if mode == ThrowPicker {
		r.text(mid+20, 465, 18, white, "AIM A THROW")
		if len(list) == 0 {
			r.text(mid+20, 141, 18, dim, "Nothing to throw.")
			return
		}
		r.text(mid+20, 506, 16, dim, "[Keypad] Aim")
		r.text(mid+20, 538, 16, dim, "[Tab] Cycle enemies")
		r.text(mid+20, 570, 16, dim, "[F / Enter] Throw for one turn")
		r.text(mid+20, 602, 16, dim, "[Esc] Cancel for free")
		r.itemDetails(g, list[selected], mode)
		return
	}
	if looting {
		r.text(mid+20, 465, 18, white, "YOUR PACK")
		r.text(mid+20, 506, 16, dim, "Bandit badges")
		r.right(bagRight-24, 506, 18, gold, fmt.Sprint(g.Pack[game.BanditBadge]))
		r.text(mid+20, 538, 16, dim, "Reserve rounds")
		r.right(bagRight-24, 538, 18, white, fmt.Sprint(g.Pack[game.Rounds]))
		if len(list) == 0 {
			r.text(mid+20, 141, 18, dim, "Nothing left to take.")
			r.text(bagLeft, 145, 20, dim, "Corpse searched")
			return
		}
		item := list[selected]
		if item != game.BanditBadge && item != game.Rounds {
			r.text(mid+20, 570, 16, dim, item.Info().Name)
			r.right(bagRight-24, 570, 18, white, fmt.Sprint(g.Pack[item]))
		}
		r.itemDetails(g, item, mode)
		return
	}
	r.text(mid+20, 465, 18, white, "ON THE GROUND")
	pile := g.Ground[g.Player]
	if pile == (game.Pack{}) {
		r.text(mid+20, 513, 16, dim, "Nothing at your feet.")
	} else {
		action := "[G] Pick up all"
		if g.CorpseHere() != "" {
			action = "[G] Search corpse"
		}
		r.right(bagRight-20, 465, 16, gold, action)
		ground := pile.List()
		w := bagRight - mid
		if len(ground) > 10 {
			w /= 2
		}
		for row, item := range ground {
			x, y := mid+(row/10)*w, 497+(row%10)*18
			r.text(x+16, y, 16, itemColor(item), item.Info().Glyph)
			r.text(x+38, y, 16, white, item.Info().Name)
			r.right(x+w-16, y, 16, white, fmt.Sprint(pile[item]))
		}
	}
	if len(list) == 0 {
		r.text(bagLeft, 141, 20, dim, "No carried items")
		r.text(mid+20, 141, 18, dim, "Your pack is empty.")
		return
	}
	r.itemDetails(g, list[selected], mode)
}

func (r *Renderer) itemDetails(g *game.Game, item game.Item, mode InventoryMode) {
	looting := mode == Loot
	count, loaded := g.Pack[item], g.Loaded[item]
	if looting {
		count, loaded = g.Ground[g.Player][item], g.GroundLoaded(item)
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
		r.text(bagLeft, 646, 16, dim, "Leave unselected items on the corpse.")
		return
	}
	if mode == ThrowPicker {
		r.text(bagLeft, 607, 18, gold, "[Enter] Select and aim")
		if g.Equipped(item) && count == 1 {
			r.text(bagLeft, 646, 16, red, "Throwing will unequip this item.")
		}
		return
	}
	if mode == EquipPicker {
		action := "[Enter] Equip"
		if g.Equipped(item) {
			action = "[Enter] Unequip"
		}
		r.text(bagLeft, 607, 18, gold, action)
		return
	}
	if mode == UsePicker {
		action := "[Enter] Use"
		if item.Food() {
			action = "[Enter] Eat"
		}
		r.text(bagLeft, 607, 18, gold, action)
		if g.HP == 100 {
			r.right(bagValue, 607, 16, dim, "Full health")
		}
		return
	}
	drop := "[D] Drop one"
	switch {
	case item.IsGear():
		equip := "[E] Equip"
		if g.Equipped(item) {
			equip = "[E] Unequip"
		}
		r.text(bagLeft, 607, 18, gold, equip)
		drop = "[D] Drop"
	case item == game.Rounds:
		drop = fmt.Sprintf("[D] Drop %d rounds", min(g.Pack[item], game.AmmoStack))
	case info.Heal > 0:
		action := "[U] Use"
		if item.Food() {
			action = "[E] Eat"
		}
		r.text(bagLeft, 607, 18, gold, action)
		if g.HP == 100 {
			r.right(bagValue, 607, 16, dim, "Full health")
		}
	case item == game.BanditBadge:
		r.text(bagLeft, 607, 16, dim, "Only carried badges count toward score.")
	case item == game.ChemLight:
		r.text(bagLeft, 607, 16, dim, "Lights on landing")
	default:
		r.text(bagLeft, 607, 16, dim, "Detonates on landing")
	}
	r.text(bagLeft, 646, 18, gold, drop)
	r.right(bagValue, 646, 18, gold, "[T] Throw")
}

func (r *Renderer) drawItemCard(g *game.Game, item game.Item, count, loaded, offset int) game.Item {
	card, info := cards[item], item.Info()
	r.right(bagValue+offset, 67, 16, card.color, card.category)
	lines := strings.Split(strings.TrimPrefix(card.art, "\n"), "\n")
	width := 0
	for _, line := range lines {
		width = max(width, len(line))
	}
	x := offset + (bagX+mid)/2 - width*5
	for j, line := range lines {
		y := 184 + (2*j-len(lines)+1)*8
		r.text(x, y, 16, card.color, line)
		if item == game.Medkit {
			if start := strings.IndexByte(line, '#'); start >= 0 {
				r.text(x+10*start, y, 16, red, strings.Repeat("#", strings.Count(line, "#")))
			}
		}
	}
	r.text(bagLeft+offset, 294, 22, white, info.Name)
	for j, line := range strings.Split(card.description, "\n") {
		r.text(bagLeft+offset, 326+j*22, 16, dim, line)
	}

	equipped := game.None
	if item != g.Weapon && info.Magazine > 0 {
		equipped = g.Weapon
	}
	if item != g.Armor && info.Protection > 0 {
		equipped = g.Armor
	}
	if item != g.Head && info.Vision > 0 {
		equipped = g.Head
	}
	comp := equipped.Info()
	y := 375
	row := func(label, value string, diff int) {
		r.text(bagLeft+offset, y, 16, dim, label)
		x := bagValue + offset
		if diff != 0 && equipped != game.None {
			color := green
			if diff < 0 {
				color = red
			}
			r.right(x, y, 18, color, fmt.Sprintf("%+d", diff))
			x -= 56
		}
		r.right(x, y, 18, white, value)
		y += 24
	}
	stat := func(label string, value, base int) { row(label, fmt.Sprint(value), value-base) }
	switch {
	case info.Magazine > 0:
		stat("LOADED", loaded, g.Loaded[equipped])
		stat("CAPACITY", info.Magazine, comp.Magazine)
		stat("RANGE", info.Range, comp.Range)
		stat("MIN DAMAGE", info.MinDamage, comp.MinDamage)
		stat("MAX DAMAGE", info.MaxDamage, comp.MaxDamage)
	case info.Protection > 0:
		stat("DAMAGE BLOCKED", info.Protection, comp.Protection)
		after := func(label string, damage int) {
			stat(label, max(0, g.HP-damage+info.Protection), max(0, g.HP-damage+comp.Protection))
		}
		after("HP AFTER MAX BITE", game.MaxBiteDamage)
		after("HP AFTER MAX SHOT", game.MaxShotDamage)
	case info.Vision > 0:
		stat("SIGHT RANGE", info.Vision, comp.Vision)
		row("BASE SIGHT", fmt.Sprintf("%d tiles", game.Sight), 0)
		row("SLOT", "Head", 0)
	case item == game.ChemLight:
		row("LIGHT RADIUS", fmt.Sprintf("%d tiles", game.ChemRadius), 0)
		row("DURATION", fmt.Sprintf("%d turns", game.ChemDuration), 0)
	case item == game.BanditBadge:
		row("VALUE", "1 point each", 0)
		row("STACK VALUE", fmt.Sprint(count), 0)
		row("CARRIED SCORE", fmt.Sprint(g.Pack[item]), 0)
	case item == game.Rounds:
		row("ROUNDS", fmt.Sprint(count), 0)
		row("WEAPON", g.Weapon.Info().Name, 0)
		if cap := g.Weapon.Info().Magazine; cap != 0 {
			row("FULL MAGAZINES", fmt.Sprint(count/cap), 0)
		}
	case item == game.RDG1:
		row("MAX RADIUS", fmt.Sprintf("%d tiles", game.SmokeRadius), 0)
		row("DURATION", fmt.Sprintf("%d turns", game.SmokeDuration), 0)
		row("GROWTH", "3 turns", 0)
	case item == game.RDG5:
		row("RADIUS", fmt.Sprintf("%d tiles", game.BlastRadius), 0)
		row("CENTER DAMAGE", fmt.Sprint(game.BlastDamage(0)), 0)
		row("EDGE DAMAGE", fmt.Sprint(game.BlastDamage(game.BlastRadius)), 0)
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
