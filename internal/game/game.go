// Package game owns the turn simulation. It has no display or wall-clock dependencies.
package game

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
)

type Enemy struct {
	Pos      Point
	Kind     string
	Weapon   Item
	HP       int
	alert    bool
	cooldown int
}

func (e *Enemy) Info() EnemyInfo {
	if e.Kind == "" {
		return catalog.enemies["rat"]
	}
	return catalog.enemies[e.Kind]
}

func (e *Enemy) FactionName() string { return catalog.factions[e.Info().Faction].Name }

func (e *Enemy) Name() string { return e.Info().Name }
func (e *Enemy) MaxHP() int   { return e.Info().HP }

// MaxEnemyDamage uses the attacks of enemies configured to spawn on this map.
func MaxEnemyDamage(kind string) int {
	damage := 0
	for _, group := range [][]spawnInfo{catalog.spawns.Near, catalog.spawns.Far} {
		for _, spawn := range group {
			enemy := catalog.enemies[spawn.Enemy]
			weapon := spawn.weapon.Info()
			switch {
			case kind == "physical" && enemy.PhysicalAttack != nil:
				damage = max(damage, enemy.PhysicalAttack.MaxDamage)
			case kind == "ranged" && weapon.Magazine > 0:
				damage = max(damage, weapon.MaxDamage)
			case kind == "melee" && weapon.Melee:
				damage = max(damage, weapon.MaxDamage)
			}
		}
	}
	return damage
}

func (e *Enemy) Condition() string {
	switch {
	case e.HP >= e.MaxHP():
		return "Unhurt"
	case e.HP*4 > e.MaxHP()*3:
		return "Grazed"
	case e.HP*2 > e.MaxHP():
		return "Wounded"
	case e.HP*4 > e.MaxHP():
		return "Badly wounded"
	default:
		return "Critical"
	}
}

type Message struct {
	Turn  int
	Text  string
	Delta int
}

type EffectKind int

const (
	NoEffect EffectKind = iota
	Shot
	Impact
	Strike
	Step
	Toss
	Flash
	Blast
	Puff
	Burn
)

type Hit struct {
	At    Point
	Delta int
}

type Effect struct {
	Kind          EffectKind
	From, To      Point
	Delta         int
	Path          []Point
	Stray         bool
	blocked       bool
	loaded        int
	rayAim        Point
	Item          Item
	Area          []Point
	RippleSources []Point
	Hits          []Hit
}

type Game struct {
	Map     Marsh
	faction Faction
	sandbox *sandboxState

	Light                      [Height][Width]Light
	LightStrength              [Height][Width]uint8
	ChemLights                 map[Point]LightSource
	Player, Exit               Point
	HP, Turn                   int
	Weapon, Armor, Head, Melee Item
	Loaded                     [itemCount]int
	modeIndex                  [itemCount]int
	Pack                       Pack
	Ground                     map[Point]Pack
	magazines                  map[Point]Pack
	Crouched                   bool
	HoldingBreath              bool
	Throwing                   Item
	Smoke                      [Height][Width]uint8
	clouds                     []cloud
	Flames                     [Height][Width]uint8
	Enemies                    []*Enemy
	Target                     *Enemy
	Cursor                     *Point
	Log                        []Message
	Corpses                    [Height][Width]string
	Blood                      [Height][Width]uint8
	rng                        *rand.Rand
	bloodRNG                   *rand.Rand
}

type Faction string

const (
	Loner   Faction = "loner"
	Duty    Faction = "duty"
	Freedom Faction = "freedom"
)

func PlayableFactions() [3]Faction { return [3]Faction{Loner, Duty, Freedom} }

func (f Faction) Name() string { return catalog.factions[string(f)].Name }

func (f Faction) Loadout() (Pack, Item, Item) {
	info := catalog.factions[string(f)]
	return info.pack, info.weapon, info.armor
}

func (g *Game) FactionName() string {
	if g.faction == "" {
		return Loner.Name()
	}
	return g.faction.Name()
}

func newGame(seed int64, faction Faction) *Game {
	start := catalog.factions[string(faction)]
	g := &Game{
		Player: pt(8, Height/2), HP: start.Health, Turn: 1, rng: rand.New(rand.NewSource(seed)),
		Weapon: start.weapon, Armor: start.armor, Pack: start.pack, faction: faction,
		bloodRNG: rand.New(rand.NewSource(^seed)),
	}
	g.Loaded[g.Weapon] = g.Weapon.Info().Magazine
	return g
}

func New(seed int64) *Game { return NewRun(seed, Loner) }

func NewRun(seed int64, faction Faction) *Game {
	g := newGame(seed, faction)
	r := g.rng

	for attempt := 0; ; attempt++ {
		if attempt == 500 {
			panic("could not generate a playable map with the configured terrain and spawn groups")
		}
		g.Map = generate(r, g.Player)
		// Draw spawns and an eastern exit from the same connected component.
		d := g.Map.routes(g.Player)
		var exits, near, far []Point
		for y, row := range d {
			for x, n := range row {
				if n == 0 || g.Map[y][x].Info().opens != 0 {
					continue
				}
				p := pt(x, y)
				dist := Distance(g.Player, p)
				switch {
				case x == Width-1:
					exits = append(exits, p)
				case dist > alertRange:
					far = append(far, p)
				case dist >= 4 && dist <= Sight && g.Visible(p):
					near = append(near, p)
				}
			}
		}
		if len(exits) == 0 || len(near) < len(catalog.spawns.Near)+5 || len(far) < len(catalog.spawns.Far)+14 {
			continue
		}
		g.Exit = exits[r.Intn(len(exits))]
		for _, pool := range [][]Point{near, far} {
			r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		}
		for i, spawn := range catalog.spawns.Near {
			g.spawnEnemy(near[i], spawn)
		}
		for i, spawn := range catalog.spawns.Far {
			g.spawnEnemy(far[i], spawn)
		}
		g.scatter(near[len(catalog.spawns.Near):], far[len(catalog.spawns.Far):])
		break
	}

	g.log("Reach the eastern exit (>).")
	return g
}

func (g *Game) spawnEnemy(p Point, spawn spawnInfo) {
	e := &Enemy{Pos: p, Kind: spawn.Enemy, Weapon: spawn.weapon}
	e.HP = e.MaxHP()
	g.Enemies = append(g.Enemies, e)
}

func (g *Game) log(format string, a ...any) {
	g.Log = append(g.Log, Message{Turn: g.Turn, Text: fmt.Sprintf(format, a...)})
	if len(g.Log) > 100 {
		g.Log = g.Log[1:]
	}
}

func (g *Game) healthLog(delta int, format string, args ...any) {
	g.log(format, args...)
	g.Log[len(g.Log)-1].Delta = delta
}

func (g *Game) playerDamage(damage int) int {
	damage = max(0, damage)
	if g.IsSandbox() {
		return damage
	}
	return min(g.HP, damage)
}

// hurtPlayer records damage after armor. Sandbox damage is displayed for practice.
func (g *Game) hurtPlayer(damage int, message string, args ...any) int {
	damage = g.playerDamage(damage)
	if !g.IsSandbox() {
		g.HP -= damage
		if damage > 0 && g.HP == 0 {
			g.poolBlood(g.Player)
		}
	}
	g.healthLog(-damage, message, args...)
	return damage
}

func (g *Game) Over() bool { return g.HP <= 0 || g.Player == g.Exit }
func (g *Game) at(p Point) *Enemy {
	for _, e := range g.Enemies {
		if e.Pos == p {
			return e
		}
	}
	return nil
}

func (g *Game) Targets() []*Enemy {
	return g.targetsWithin(g.Weapon.Info().Range)
}

func (g *Game) targetsWithin(limit int) []*Enemy {
	var out []*Enemy
	for _, e := range g.Enemies {
		if Distance(g.Player, e.Pos) <= limit && g.InFieldOfView(e.Pos) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return Distance(g.Player, out[i].Pos) < Distance(g.Player, out[j].Pos) })
	return out
}

func (g *Game) Cycle() {
	if g.Throwing != None {
		targets := g.targetsWithin(g.Throwing.Info().ThrowRange)
		if len(targets) > 0 {
			i := slices.IndexFunc(targets, func(e *Enemy) bool { return e.Pos == *g.Cursor })
			*g.Cursor = targets[(i+1)%len(targets)].Pos
		}
		return
	}
	if g.Cursor != nil {
		g.cycleView()
		return
	}
	if g.Weapon == None {
		g.log("Equip a weapon first.")
		return
	}
	targets := g.Targets()
	if len(targets) == 0 {
		g.Target = nil
		g.log("No clear shot within %d tiles.", g.Weapon.Info().Range)
		return
	}
	for i, e := range targets {
		if e == g.Target {
			g.Target = targets[(i+1)%len(targets)]
			return
		}
	}
	g.Target = targets[0]
}

// Use the last square crossed before impact, exactly as shown on the keypad.
func (g *Game) protection(from, to Point, crouch bool) int {
	line := Line(from, to)
	if len(line) <= 2 {
		return 0
	}
	strength := 15
	if crouch {
		strength = 25
	}
	if g.Map.At(line[len(line)-2]).Cover() == 0 {
		return 0
	}
	return strength
}

func (g *Game) rangedChance(weapon ItemInfo, from, to Point, shooterCrouched, targetCrouched bool) int {
	chance := weapon.Accuracy - weapon.AccuracyFalloff*Distance(from, to)
	chance -= g.protection(from, to, targetCrouched)
	if shooterCrouched {
		chance += weapon.CrouchAccuracyBonus
	}
	if targetCrouched {
		chance -= 8
	}
	return max(10, min(95, chance))
}

func (g *Game) Chance(e *Enemy) int {
	weapon := g.Weapon.Info()
	chance := g.rangedChance(weapon, g.Player, e.Pos, g.Crouched, false)
	if g.HoldingBreath {
		return min(100, chance+weapon.BreathAccuracyBonus)
	}
	return chance
}

func (g *Game) hits(accuracy int) bool {
	return accuracy >= 100 || (accuracy > 0 && g.rng.Intn(100) < accuracy)
}

func (g *Game) damage(e *Enemy, amount int) {
	e.HP -= amount
	if e.HP > 0 {
		if g.Visible(e.Pos) {
			g.healthLog(-amount, "%s hit. %s.", e.Name(), e.Condition())
		}
		return
	}
	if g.Visible(e.Pos) {
		g.healthLog(-amount, "%s killed.", e.Name())
	}
	g.Corpses[e.Pos.Y][e.Pos.X] = e.Name()
	g.poolBlood(e.Pos)
	g.dropLoot(e)
	g.scheduleRespawn(e)
	for i, other := range g.Enemies {
		if e == other {
			g.Enemies = append(g.Enemies[:i], g.Enemies[i+1:]...)
			break
		}
	}
	if g.Target == e {
		g.Target = nil
	}
}

type Action int

const (
	Move Action = iota
	Fire
	Reload
	Stance
	Wait
	HoldBreath
	Throw
)

// Turn holds the enemy phase between visible actions. Advance resumes the
// simulation, so the HUD and log never reveal an attack before it plays.
type Turn struct {
	Effect           Effect
	g                *Game
	routes           distances
	next             int
	order            []*Enemy
	burned           bool
	aim              *Enemy
	remaining, fired int
}

// Act resolves a whole turn without pauses for headless simulations.
func (g *Game) Act(a Action, delta Point) bool {
	t := g.Begin(a, delta)
	if t == nil {
		return false
	}
	for t.Advance() {
	}
	return true
}

// Begin resolves the player's action. A rejected command spends no turn.
func (g *Game) Begin(a Action, delta Point) *Turn {
	if g.Over() || (g.Cursor != nil && a != Throw) {
		return nil
	}
	if (a == Fire || a == Reload || a == HoldBreath) && g.Weapon == None {
		g.log("Equip a weapon first.")
		return nil
	}
	t := &Turn{g: g}
	switch a {
	case Move:
		to := g.Player.Add(delta)
		if !g.Map.step(g.Player, to) {
			g.log("Path blocked.")
			return nil
		}
		if e := g.at(to); e != nil {
			item := g.MeleeWeapon()
			weapon := item.Info()
			t.Effect = Effect{Kind: Strike, From: g.Player, To: to, Item: item}
			if g.hits(weapon.Accuracy) {
				damage := weapon.MinDamage + g.rng.Intn(weapon.MaxDamage-weapon.MinDamage+1)
				t.Effect.Delta = -min(e.HP, damage)
			}
			g.resolveAttack(t.Effect)
		} else {
			if opened := g.Map.At(to).Info().opens; opened != 0 {
				g.Map[to.Y][to.X] = opened
			}
			g.Player = to

			g.HoldingBreath = false
			g.Crouched = false
			if corpse := g.CorpseHere(); corpse != "" {
				g.log("%s corpse. [G] Search.", corpse)
			} else if pile := g.Ground[to]; pile != (Pack{}) {
				g.log("Here: %s. [G] Pick up.", pile.Summary())
			}
		}
	case Throw:
		if g.Throwing == None || g.Cursor == nil || g.Pack[g.Throwing] == 0 || g.ThrowProblem(*g.Cursor) != "" {
			return nil
		}
		i := g.Throwing
		path := g.throwPath(*g.Cursor, false)
		t.Effect = Effect{Kind: Toss, Item: i, From: g.Player, To: path[len(path)-1], Path: path, loaded: g.removeItem(i, 1)}
		g.CancelThrow()
	case HoldBreath:
		if g.HoldingBreath {
			g.log("Already holding your breath.")
			return nil
		}
		g.HoldingBreath = true
		g.log("Holding breath. Next shot +%d%%. Moving cancels.", g.Weapon.Info().BreathAccuracyBonus)
	case Fire:
		if g.Loaded[g.Weapon] == 0 {
			g.log("Empty magazine. Press R to reload.")
			return nil
		}
		if g.Target == nil || !g.InFieldOfView(g.Target.Pos) {
			g.log("Press TAB to select a target.")
			return nil
		}
		t.aim = g.Target
		t.remaining = min(int(g.Mode()), g.Loaded[g.Weapon])
		t.shoot()
		for _, other := range g.Enemies {
			if Distance(g.Player, other.Pos) <= 18 {
				other.alert = true
			}
		}
	case Stance:
		g.Crouched = !g.Crouched
		if g.Crouched {
			g.log("Crouched. Better aim and cover.")
		} else {
			g.log("Standing.")
		}
	case Reload:
		if g.Loaded[g.Weapon] == g.Weapon.Info().Magazine {
			g.log("Magazine already full.")
			return nil
		}
		ammo := g.Weapon.Ammo()
		if g.Pack[ammo] == 0 {
			g.log("No %s left.", ammo.Info().Name)
			return nil
		}
		n := min(g.Weapon.Info().Magazine-g.Loaded[g.Weapon], g.Pack[ammo])
		g.Loaded[g.Weapon] += n
		g.Pack[ammo] -= n
		g.log("Reloaded %d rounds.", n)
	case Wait:
	default:
		return nil
	}
	// A stray round can kill an actor during another enemy's action.
	t.order = slices.Clone(g.Enemies)
	t.routes = g.Map.routes(g.Player)
	return t
}

// Advance skips idle and unseen actors, and stops at the next visible action.
func (t *Turn) Advance() bool {
	g := t.g
	// Keep the target and its health unchanged until the bullet arrives.
	if t.Effect.Kind == Shot {
		g.resolveAttack(t.Effect)
		t.Effect.Kind = Impact
		return true
	}
	if t.remaining > 0 {
		t.shoot()
		return true
	}
	if t.Effect.Kind == Toss && (t.Effect.Item.Info().Landing == "smoke" || t.Effect.Item.Info().Landing == "blast") {
		t.Effect = g.flash(t.Effect)
		return true
	}
	if t.Effect.Kind == Toss || t.Effect.Kind == Flash {
		t.Effect = g.land(t.Effect)
		g.relight()
		if t.Effect.Kind == Blast {
			t.routes = g.Map.routes(g.Player)
		}
		return true
	}
	t.Effect = Effect{}
	for !g.Over() && t.next < len(t.order) {
		e := t.order[t.next]
		t.next++
		if e.HP <= 0 {
			continue
		}
		t.Effect = g.enemyAction(e, &t.routes)
		if t.Effect.Kind != NoEffect {
			return true
		}
	}
	if !t.burned && !g.Over() {
		t.burned = true
		t.Effect = g.burn()
		if t.Effect.Kind != NoEffect {
			return true
		}
	}
	g.Turn++
	g.respawnEnemies()
	g.refreshSmoke()
	g.relight()

	if e := g.Target; e != nil && (!g.InFieldOfView(e.Pos) || Distance(g.Player, e.Pos) > g.Weapon.Info().Range) {
		g.Target = nil
		g.log("Target lost.")
	}
	return false
}

func (g *Game) enemyAction(e *Enemy, d *distances) Effect {
	dist := Distance(g.Player, e.Pos)
	seen := g.Visible(e.Pos)
	canSeePlayer := (dist <= Sight || g.Light[g.Player.Y][g.Player.X] != Dark) && g.clearView(e.Pos, g.Player)
	if canSeePlayer && dist <= alertRange {
		e.alert = true
	}
	if !e.alert {
		return Effect{}
	}
	if e.cooldown > 0 {
		e.cooldown--
		return Effect{}
	}
	weapon := e.Weapon.Info()
	physical := e.Info().PhysicalAttack
	ranged := weapon.Magazine > 0
	if ranged && canSeePlayer && dist <= weapon.Range {
		e.cooldown = weapon.Cooldown
		shot := Effect{Kind: Shot, From: e.Pos, To: g.Player, Item: e.Weapon}
		damage := weapon.MinDamage + g.rng.Intn(weapon.MaxDamage-weapon.MinDamage+1)
		if !g.hits(g.rangedChance(weapon, e.Pos, g.Player, false, g.Crouched)) {
			return g.missedRound(shot, damage)
		}
		shot.Delta = -g.playerDamage(damage - g.Armor.Info().Protection)
		shot.blocked = shot.Delta == 0
		return shot
	}
	if !ranged && (weapon.Melee || physical != nil) && g.Map.step(e.Pos, g.Player) {
		accuracy, low, high, cooldown := weapon.Accuracy, weapon.MinDamage, weapon.MaxDamage, weapon.Cooldown
		if physical != nil {
			accuracy, low, high, cooldown = 100, physical.MinDamage, physical.MaxDamage, physical.Cooldown
			if physical.Accuracy != nil {
				accuracy = *physical.Accuracy
			}
		}
		e.cooldown = cooldown
		attack := Effect{Kind: Strike, From: e.Pos, To: g.Player, Item: e.Weapon}
		if g.hits(accuracy) {
			damage := low + g.rng.Intn(high-low+1)
			attack.Delta = -g.playerDamage(damage - g.Armor.Info().Protection)
			if attack.Delta == 0 {
				g.log("Your armor blocked the hit.")
				return attack
			}
		}
		g.resolveAttack(attack)
		return attack
	}
	if g.IsSandbox() {
		return Effect{}
	}
	next := e.Pos
	for _, delta := range directions {
		q := e.Pos.Add(delta)
		if q != g.Player && q != g.Exit && g.Map.step(e.Pos, q) && d[q.Y][q.X] < d[next.Y][next.X] && g.at(q) == nil {
			next = q
		}
	}
	from := e.Pos
	if opened := g.Map.At(next).Info().opens; opened != 0 {
		g.Map[next.Y][next.X] = opened
	}
	e.Pos = next
	if next != from && (seen || g.Visible(next)) {
		return Effect{Kind: Step, From: from, To: next}
	}
	return Effect{}
}

func (g *Game) resolveAttack(attack Effect) {
	if attack.Delta == 0 {
		if attack.blocked {
			g.log("Your armor blocked the hit.")
		} else if attack.Kind == Strike && attack.From == g.Player {
			g.log("Melee strike missed.")
		} else if attack.Kind == Strike {
			g.log("%s missed.", g.at(attack.From).Name())
		} else if attack.From == g.Player {
			g.log("Shot missed.")
		} else {
			g.log("%s fired and missed.", g.at(attack.From).Name())
		}
		return
	}
	if attack.Kind == Shot {
		g.splatterBlood(attack)
	}
	if attack.To == g.Player {
		g.hurtPlayer(-attack.Delta, "%s hit you.", g.at(attack.From).Name())
		return
	}
	e := g.at(attack.To)
	if attack.Stray && g.Visible(attack.To) {
		g.log("Stray round hit a %s.", e.Name())
	}
	g.damage(e, -attack.Delta)
}
