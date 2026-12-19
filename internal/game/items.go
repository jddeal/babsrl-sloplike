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
	Knife
	Binoculars
	firstCustomItem

	AmmoStack = 8
	itemCount = 128
)

// Ammunition is counted as loose rounds. The loaded magazine is separate.
type Pack [itemCount]int

type ItemInfo struct {
	AmmoID    string `json:"ammo"`
	AmmoStack int    `json:"ammo_stack"`
	Caliber   string `json:"caliber"`
	ammo      Item

	Melee               bool `json:"melee"`
	Accuracy            int  `json:"accuracy"`
	AccuracyFalloff     int  `json:"accuracy_falloff"`
	CrouchAccuracyBonus int  `json:"crouch_accuracy_bonus"`
	BreathAccuracyBonus int  `json:"breath_accuracy_bonus"`
	Recoil              int  `json:"recoil"`
	Cooldown            int  `json:"cooldown"`

	EffectRadius   int `json:"effect_radius"`
	EffectDuration int `json:"effect_duration"`
	EffectDamage   int `json:"effect_damage"`
	EffectFalloff  int `json:"effect_falloff"`
	Appearance
	Category       string     `json:"category"`
	Modes          []FireMode `json:"-"`
	FireModes      []string   `json:"modes"`
	Vision         int        `json:"vision"`
	Heal           int        `json:"heal"`
	Protection     int        `json:"protection"`
	Magazine       int        `json:"magazine"`
	Range          int        `json:"range"`
	MinDamage      int        `json:"min_damage"`
	MaxDamage      int        `json:"max_damage"`
	ThrowRange     int        `json:"throw_range"`
	ImpactDamage   int        `json:"impact_damage"`
	Use            string     `json:"use"`
	Landing        string     `json:"landing"`
	PenetratesWood bool       `json:"penetrates_wood"`
	factionPatch   string
}

func (i Item) Info() ItemInfo { return catalog.items[i] }
func (i Item) Ammo() Item     { return i.Info().ammo }

func (i Item) IsGear() bool {
	info := i.Info()
	return info.IsWeapon() || info.Protection > 0 || info.Vision > 0
}

func (i Item) Stackable() bool      { return !i.IsGear() }
func (i Item) FactionPatch() string { return i.Info().factionPatch }

func (i ItemInfo) IsWeapon() bool { return i.Magazine > 0 || i.Melee }

func (g *Game) MeleeWeapon() Item {
	if g.Melee != None {
		return g.Melee
	}
	return Knife
}

func (g *Game) Equipped(i Item) bool {
	return i != None && (g.Weapon == i || g.Armor == i || g.Head == i || g.Melee == i)
}

func (i Item) Food() bool { return i.Info().Use == "eat" }

// Each weapon type has one active magazine. Spare copies are unloaded.
func (g *Game) ToggleEquip(i Item) {
	if !i.IsGear() || g.Pack[i] == 0 {
		return
	}
	slot := &g.Armor
	if i.Info().Magazine > 0 {
		slot = &g.Weapon
	} else if i.Info().Melee {
		slot = &g.Melee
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

	if g.Target != nil && (Distance(g.Player, g.Target.Pos) > g.Weapon.Info().Range || !g.InFieldOfView(g.Target.Pos)) {
		g.Target = nil
	}
}

// EquipSpare promotes an unloaded copy. The previous copy's rounds
// go to reserve because only the primary copy holds a magazine.
func (g *Game) EquipSpare(i Item) {
	if i.Stackable() || g.Pack[i] < 2 {
		return
	}
	if rounds := g.Loaded[i]; rounds > 0 {
		g.Pack[i.Ammo()] += rounds
		g.Loaded[i] = 0
	}
	if g.Equipped(i) {
		g.log("Equipped spare %s.", i.Info().Name)
	} else {
		g.ToggleEquip(i)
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
	// One nearby find introduces pickup. Distant supplies share the
	// enemies' reachable region and use unoccupied tiles.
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
	if Binoculars.Info().Name != "" {
		g.Ground[far[14]] = Pack{Binoculars: 1}
	}
	for index, p := range append(near[:3:3], far[:9]...) {
		kind := []Item{Medkit, Rations, Rounds, Bandage}[index%4]
		var stack Pack
		stack[kind] = 1
		if kind == Rounds {
			if ammo := g.Weapon.Ammo(); ammo != None && index != 2 {
				kind = ammo
				stack = Pack{}
			}
			stack[kind] = kind.Info().AmmoStack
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
		g.take(i, pile[i], true)
	}
	g.log("Picked up %s.", pile.Summary())
}

func (g *Game) Drop(i Item) {
	g.DropCopy(i, false)
}

func (g *Game) DropCopy(i Item, primary bool) {
	if g.Pack[i] == 0 {
		return
	}

	n := 1
	if stack := i.Info().AmmoStack; stack > 0 {
		n = min(stack, g.Pack[i])
	}
	loaded := g.removeItem(i, n, primary)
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
	patch := catalog.factions[e.Info().Faction].patch
	if patch != None {
		g.place(e.Pos, patch, 1)
	}
	for _, drop := range e.Info().Loot {
		item := drop.resolved
		switch drop.Item {
		case "equipped_weapon":
			item = e.Weapon
		case "equipped_ammo":
			item = e.Weapon.Ammo()
		}
		if item == None || item == patch || (drop.Roll > 0 && g.rng.Intn(drop.Roll) < drop.Roll-drop.Chance) {
			continue
		}
		count := drop.Min
		if drop.Max > drop.Min {
			count += g.rng.Intn(drop.Max - drop.Min + 1)
		}
		g.place(e.Pos, item, count)
	}
}

// Drop or throw spare copies first, keeping the active magazine in use.
func (g *Game) removeItem(i Item, n int, primary bool) int {
	primary = primary || g.Pack[i] == n
	if primary && g.Equipped(i) {
		g.ToggleEquip(i)
	}
	g.Pack[i] -= n
	if !primary || i.Info().Magazine == 0 {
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
		g.place(p, i.Ammo(), n)
		return
	}
	mags[i] = n
	g.magazines[p] = mags
}

func (g *Game) CorpseHere() string { return g.Corpses[g.Player.Y][g.Player.X] }

func (g *Game) LootHere() string {
	if corpse := g.CorpseHere(); corpse != "" {
		return corpse + " corpse"
	}
	if g.Map.At(g.Player) == Stash {
		return Stash.Info().Name
	}
	return ""
}

func (g *Game) TakeLoot(i Item) {
	g.TakeLootCopy(i, true)
}

func (g *Game) TakeLootCopy(i Item, primary bool) {
	if g.LootHere() == "" {
		return
	}
	n := g.Ground[g.Player][i]
	if !i.Stackable() {
		n = min(1, n)
	}
	if n > 0 {
		g.take(i, n, primary)
		g.log("Took %s x%d.", i.Info().Name, n)
	}
}

func (g *Game) GroundLoaded(i Item) int { return g.GroundLoadedAt(g.Player, i) }

func (g *Game) GroundLoadedAt(p Point, i Item) int { return g.magazines[p][i] }

func (g *Game) take(i Item, n int, primary bool) {
	p := g.Player
	pile := g.Ground[p]
	if rounds := g.GroundLoaded(i); rounds > 0 && (primary || n == pile[i]) {
		if g.Pack[i] == 0 {
			g.Loaded[i] = rounds
		} else {
			g.Pack[i.Ammo()] += rounds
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
	pile[i] -= n
	if pile == (Pack{}) {
		delete(g.Ground, p)
	} else {
		g.Ground[p] = pile
	}
}

func (i ItemInfo) BlastDamage(distance int) int {
	return max(0, i.EffectDamage-i.EffectFalloff*distance)
}
