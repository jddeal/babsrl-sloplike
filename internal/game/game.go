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
	Bandit   bool
	Weapon   Item
	HP       int
	alert    bool
	cooldown int
}

func (e *Enemy) Name() string {
	if e.Bandit {
		return "Bandit"
	}
	return "Rat"
}

func (e *Enemy) MaxHP() int {
	if e.Bandit {
		return 44
	}
	return 16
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

const (
	BreathBonus   = 20
	MaxBiteDamage = 10
	MaxShotDamage = 18
)

type Hit struct {
	At    Point
	Delta int
}

type Effect struct {
	Kind     EffectKind
	From, To Point
	Delta    int
	Path     []Point
	Stray    bool
	loaded   int
	Item     Item
	Area     []Point
	Hits     []Hit
}

type Game struct {
	Map Marsh

	Light               [Height][Width]Light
	LightStrength       [Height][Width]uint8
	ChemLights          map[Point]int
	Player, Exit        Point
	HP, Turn            int
	Weapon, Armor, Head Item
	Loaded              [itemCount]int
	modeIndex           [itemCount]int
	Pack                Pack
	Ground              map[Point]Pack
	magazines           map[Point]Pack
	Crouched            bool
	HoldingBreath       bool
	Throwing            Item
	Smoke               [Height][Width]uint8
	clouds              []cloud
	Flames              [Height][Width]uint8
	Enemies             []*Enemy
	Target              *Enemy
	Cursor              *Point
	Log                 []Message
	Corpses             [Height][Width]string
	rng                 *rand.Rand
}

func New(seed int64) *Game {
	r := rand.New(rand.NewSource(seed))
	g := &Game{
		Player: pt(8, Height/2), HP: 100, Turn: 1, rng: r,
		Weapon: PM, Armor: Jacket,
		Loaded: [itemCount]int{PM: PM.Info().Magazine},
		Pack:   Pack{PM: 1, Jacket: 1, Medkit: 1, Bandage: 2, Rations: 1, Rounds: 40, RDG1: 1, RDG5: 1, ChemLight: 1},
	}
	for {
		g.Map = generate(r, g.Player)
		// Draw spawns and an eastern exit from the same connected component.
		d := g.Map.routes(g.Player)
		var exits, near, far []Point
		for y, row := range d {
			for x, n := range row {
				if n == 0 || g.Map[y][x] == Door {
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
		if len(exits) == 0 || len(near) < 8 || len(far) < 21 {
			continue
		}
		g.Exit = exits[r.Intn(len(exits))]
		for _, pool := range [][]Point{near, far} {
			r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		}
		for i, p := range append(near[:3:3], far[:7]...) {
			e := &Enemy{Pos: p, Bandit: i%3 == 0}
			if e.Bandit {
				e.Weapon = PM
				if i == 6 {
					e.Weapon = Carbine
				}
			}
			e.HP = e.MaxHP()
			g.Enemies = append(g.Enemies, e)
		}
		g.scatter(near[3:], far[7:])
		break
	}

	g.log("Reach the eastern exit (>).")
	return g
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
		if Distance(g.Player, e.Pos) <= limit && g.Visible(e.Pos) {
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

func (g *Game) Chance(e *Enemy) int {
	chance := 104 - 5*Distance(g.Player, e.Pos) - g.protection(g.Player, e.Pos, false)
	if g.Crouched {
		chance += 12
	}
	if !e.Bandit {
		chance -= 6
	}
	chance = max(10, min(95, chance))
	if g.HoldingBreath {
		return min(100, chance+BreathBonus)
	}
	return chance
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
	g.dropLoot(e)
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
			t.Effect = Effect{Kind: Strike, From: g.Player, To: to, Delta: -min(e.HP, 12+g.rng.Intn(10))}
			g.resolveAttack(t.Effect)
		} else {
			if g.Map.At(to) == Door {
				g.Map[to.Y][to.X] = Road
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
		g.log("Holding breath. Next shot +%d%%. Moving cancels.", BreathBonus)
	case Fire:
		if g.Loaded[g.Weapon] == 0 {
			g.log("Empty magazine. Press R to reload.")
			return nil
		}
		if g.Target == nil || !g.Visible(g.Target.Pos) {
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
		if g.Pack[Rounds] == 0 {
			g.log("No ammo left. Move into enemies to use your knife.")
			return nil
		}
		n := min(g.Weapon.Info().Magazine-g.Loaded[g.Weapon], g.Pack[Rounds])
		g.Loaded[g.Weapon] += n
		g.Pack[Rounds] -= n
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
		t.Effect.Kind = Impact
		g.resolveAttack(t.Effect)
		return true
	}
	if t.remaining > 0 {
		t.shoot()
		return true
	}
	if t.Effect.Kind == Toss && (t.Effect.Item == RDG1 || t.Effect.Item == RDG5) {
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
	g.refreshSmoke()
	g.relight()

	if e := g.Target; e != nil && (!g.Visible(e.Pos) || Distance(g.Player, e.Pos) > g.Weapon.Info().Range) {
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
	bite := !e.Bandit && g.Map.step(e.Pos, g.Player)
	if bite || (e.Bandit && canSeePlayer && dist <= 9) {
		attack := Effect{Kind: Strike, From: e.Pos, To: g.Player}
		damage := MaxBiteDamage - 4 + g.rng.Intn(5)
		if e.Bandit {
			e.cooldown = 1
			damage += MaxShotDamage - MaxBiteDamage
			attack.Kind = Shot
			attack.Item = e.Weapon
			chance := 80 - dist*4 - g.protection(e.Pos, g.Player, g.Crouched)
			if g.Crouched {
				chance -= 8
			}
			if g.rng.Intn(100) >= max(5, chance) {
				return g.missedRound(attack, damage)
			}
		}
		attack.Delta = -min(g.HP, damage-g.Armor.Info().Protection)
		if bite {
			g.resolveAttack(attack)
		}
		return attack
	}
	next := e.Pos
	for _, delta := range directions {
		q := e.Pos.Add(delta)
		if q != g.Player && q != g.Exit && g.Map.step(e.Pos, q) && d[q.Y][q.X] < d[next.Y][next.X] && g.at(q) == nil {
			next = q
		}
	}
	from := e.Pos
	if g.Map.At(next) == Door {
		g.Map[next.Y][next.X] = Road
	}
	e.Pos = next
	if next != from && (seen || g.Visible(next)) {
		return Effect{Kind: Step, From: from, To: next}
	}
	return Effect{}
}

func (g *Game) resolveAttack(attack Effect) {
	if attack.Delta == 0 {
		if attack.From == g.Player {
			g.log("Shot missed.")
		} else {
			g.log("Bandit fired and missed.")
		}
		return
	}
	if attack.To == g.Player {
		g.HP += attack.Delta
		g.healthLog(attack.Delta, "%s hit you.", g.at(attack.From).Name())
		return
	}
	e := g.at(attack.To)
	if attack.Stray && g.Visible(attack.To) {
		g.log("Stray round hit a %s.", e.Name())
	}
	g.damage(e, -attack.Delta)
}
