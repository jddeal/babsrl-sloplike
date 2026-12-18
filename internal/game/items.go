package game

import (
	"fmt"
	"strings"
)

type Item int

const (
	None Item = iota
	PM
	Carbine
	Jacket
	Vest
	Medkit
	Bandage
	Rations
	Rounds
	RDG1
	RDG5
	Meat
	BanditBadge
	Headlamp
	NVGs
	ChemLight
	itemCount

	AmmoStack = 8
)

// Ammunition is counted as loose rounds. The loaded magazine is separate.
type Pack [itemCount]int

type ItemInfo struct {
	Name, Glyph              string
	Modes                    []FireMode
	Vision                   int
	Heal, Protection         int
	Magazine, Range          int
	MinDamage, MaxDamage     int
	ThrowRange, ImpactDamage int
}

var items = [itemCount]ItemInfo{
	Headlamp:    {Name: "Headlamp", Glyph: "h", Vision: 7, ThrowRange: 6, ImpactDamage: 2},
	NVGs:        {Name: "NVGs", Glyph: "n", Vision: 10, ThrowRange: 5, ImpactDamage: 3},
	ChemLight:   {Name: "Chem light", Glyph: "l", ThrowRange: 9},
	Meat:        {Name: "Mutant meat", Glyph: "m", Heal: 6, ThrowRange: 5, ImpactDamage: 2},
	BanditBadge: {Name: "Bandit badge", Glyph: "$", ThrowRange: 6, ImpactDamage: 1},
	None:        {Name: "None"},
	PM:          {Name: "PM Pistol", Modes: []FireMode{Single}, Glyph: "→", Magazine: 8, Range: 11, MinDamage: 21, MaxDamage: 30, ThrowRange: 6, ImpactDamage: 5},
	Carbine:     {Name: "MK-9 Carbine", Modes: []FireMode{Single, Burst}, Glyph: "→", Magazine: 16, Range: 14, MinDamage: 17, MaxDamage: 24, ThrowRange: 4, ImpactDamage: 7},
	Jacket:      {Name: "Field jacket", Glyph: "[", Protection: 3, ThrowRange: 5, ImpactDamage: 2},
	Vest:        {Name: "Patrol vest", Glyph: "[", Protection: 5, ThrowRange: 3, ImpactDamage: 6},
	Medkit:      {Name: "Medkit", Glyph: "+", Heal: 35, ThrowRange: 6, ImpactDamage: 4},
	Bandage:     {Name: "Bandage", Glyph: "+", Heal: 12, ThrowRange: 5, ImpactDamage: 1},
	Rations:     {Name: "Tinned stew", Glyph: "&", Heal: 8, ThrowRange: 7, ImpactDamage: 5},
	Rounds:      {Name: "9x18mm rounds", Glyph: ".", ThrowRange: 6, ImpactDamage: 1},
	RDG1:        {Name: "RDG-1 Smoke", Glyph: "s", ThrowRange: 9},
	RDG5:        {Name: "RDG-5 Blast", Glyph: "*", ThrowRange: 9},
}

func (i Item) Info() ItemInfo { return items[i] }
func (i Item) IsGear() bool {
	return i.Info().Magazine > 0 || i.Info().Protection > 0 || i.Info().Vision > 0
}

func (g *Game) Equipped(i Item) bool {
	return i != None && (g.Weapon == i || g.Armor == i || g.Head == i)
}

func (i Item) Food() bool { return i == Meat || i == Rations }

// Each weapon type has one active magazine. Spare copies are unloaded.
func (g *Game) ToggleEquip(i Item) {
	if !i.IsGear() || g.Pack[i] == 0 {
		return
	}
	slot := &g.Armor
	if i.Info().Magazine > 0 {
		slot = &g.Weapon
	} else if i.Info().Vision > 0 {
		slot = &g.Head
	}
	if *slot == i {
		*slot = None
		g.log("Unequipped %s.", i.Info().Name)
	} else {
		*slot = i
		g.log("Equipped %s.", i.Info().Name)
	}

	if g.Target != nil && (Distance(g.Player, g.Target.Pos) > g.Weapon.Info().Range || !g.Visible(g.Target.Pos)) {
		g.Target = nil
	}
}

func (p Pack) List() []Item {
	var list []Item
	for i, n := range p {
		if n > 0 {
			list = append(list, Item(i))
		}
	}
	return list
}
func (p Pack) Summary() string {
	var names []string
	for _, i := range p.List() {
		name := i.Info().Name
		if p[i] > 1 {
			name = fmt.Sprintf("%s x%d", name, p[i])
		}
		names = append(names, name)
	}
	if len(names) > 3 {
		return fmt.Sprintf("%d item types", len(names))
	}
	return strings.Join(names, ", ")
}

func (g *Game) scatter(near, far []Point) {
	g.Ground = make(map[Point]Pack)
	// One nearby find introduces pickup. The rest use the same reachable
	// spawn pools as enemies, excluding the positions they already occupy.
	g.Ground[g.Player.Add(pt(1, 0))] = Pack{Bandage: 1}
	// One upgrade is visible at spawn. The second lies further out.
	gear := [2]Item{Carbine, Vest}
	if g.rng.Intn(2) == 0 {
		gear[0], gear[1] = gear[1], gear[0]
	}
	for index, p := range []Point{near[3], far[9]} {
		var stack Pack
		stack[gear[index]] = 1
		g.Ground[p] = stack
		if gear[index] == Carbine {
			g.storeMagazine(p, Carbine, Carbine.Info().Magazine)
		}
	}
	g.Ground[far[10]] = Pack{RDG1: 1}
	g.Ground[far[11]] = Pack{RDG5: 1}
	g.Ground[near[4]] = Pack{Headlamp: 1}
	g.Ground[far[12]] = Pack{NVGs: 1}
	g.Ground[far[13]] = Pack{ChemLight: 2}
	for index, p := range append(near[:3:3], far[:9]...) {
		kind := []Item{Medkit, Rations, Rounds, Bandage}[index%4]
		var stack Pack
		stack[kind] = 1
		if kind == Rounds {
			stack[kind] = AmmoStack
		}
		g.Ground[p] = stack
	}
}

// Inventory operations intentionally do not start a combat turn.
func (g *Game) Pickup() {
	pile := g.Ground[g.Player]
	if pile == (Pack{}) {
		g.log("Nothing to pick up.")
		return
	}
	for _, i := range pile.List() {
		g.take(i)
	}
	g.log("Picked up %s.", pile.Summary())
}

func (g *Game) Drop(i Item) {
	if g.Pack[i] == 0 {
		return
	}

	n := 1
	if i == Rounds {
		n = min(AmmoStack, g.Pack[i])
	}
	loaded := g.removeItem(i, n)
	g.place(g.Player, i, n)
	g.storeMagazine(g.Player, i, loaded)
	g.log("Dropped %s x%d.", i.Info().Name, n)
}

func (g *Game) place(p Point, i Item, n int) {
	if g.Ground == nil {
		g.Ground = make(map[Point]Pack)
	}
	pile := g.Ground[p]
	pile[i] += n
	g.Ground[p] = pile
}

func (g *Game) Consume(i Item) int {
	info := i.Info()
	if g.Pack[i] == 0 || info.Heal == 0 {
		return 0
	}
	if g.HP >= 100 {
		g.log("Already at full health.")
		return 0
	}
	n := min(info.Heal, 100-g.HP)
	g.Pack[i]--
	g.HP += n
	g.healthLog(n, "%s restored health.", info.Name)
	return n
}

func (g *Game) dropLoot(e *Enemy) {
	if !e.Bandit {
		if g.rng.Intn(3) != 0 {
			g.place(e.Pos, Meat, 1)
		}
		return
	}
	g.place(e.Pos, BanditBadge, 1)
	if g.rng.Intn(4) != 0 {
		g.place(e.Pos, Rounds, 3+g.rng.Intn(6))
	}
	if e.Weapon != None && g.rng.Intn(2) == 0 {
		g.place(e.Pos, e.Weapon, 1)
	}
}

// Drop or throw spare copies first, keeping the active magazine in use.
func (g *Game) removeItem(i Item, n int) int {
	if g.Pack[i] == n && g.Equipped(i) {
		g.ToggleEquip(i)
	}
	g.Pack[i] -= n
	if g.Pack[i] > 0 || i.Info().Magazine == 0 {
		return 0
	}
	loaded := g.Loaded[i]
	g.Loaded[i] = 0
	return loaded
}

func (g *Game) storeMagazine(p Point, i Item, n int) {
	if n == 0 {
		return
	}
	if g.magazines == nil {
		g.magazines = make(map[Point]Pack)
	}
	mags := g.magazines[p]
	if mags[i] > 0 {
		g.place(p, Rounds, n)
		return
	}
	mags[i] = n
	g.magazines[p] = mags
}

func (g *Game) CorpseHere() string { return g.Corpses[g.Player.Y][g.Player.X] }

func (g *Game) TakeLoot(i Item) {
	if g.CorpseHere() == "" {
		return
	}
	if n := g.take(i); n > 0 {
		g.log("Took %s x%d.", i.Info().Name, n)
	}
}

func (g *Game) GroundLoaded(i Item) int { return g.GroundLoadedAt(g.Player, i) }

func (g *Game) GroundLoadedAt(p Point, i Item) int { return g.magazines[p][i] }

func (g *Game) take(i Item) int {
	p := g.Player
	pile := g.Ground[p]
	n := pile[i]
	if n == 0 {
		return 0
	}
	if rounds := g.GroundLoaded(i); rounds > 0 {
		if g.Pack[i] == 0 {
			g.Loaded[i] = rounds
		} else {
			g.Pack[Rounds] += rounds
		}
		mags := g.magazines[p]
		mags[i] = 0
		if mags == (Pack{}) {
			delete(g.magazines, p)
		} else {
			g.magazines[p] = mags
		}
	}
	g.Pack[i] += n
	pile[i] = 0
	if pile == (Pack{}) {
		delete(g.Ground, p)
	} else {
		g.Ground[p] = pile
	}
	return n
}
