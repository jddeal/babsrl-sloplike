package game

import (
	"maps"
	"slices"
)

type sandboxState struct {
	respawns  []respawn
	revealMap bool
}

type respawn struct {
	at     Point
	kind   string
	weapon Item
	ready  int
}

const sandboxRespawnDelay = 3

func NewSandbox(seed int64, faction Faction) *Game {
	g := newGame(seed, faction)
	g.sandbox = &sandboxState{}
	g.Player, g.Exit = pt(5, 9), pt(-1, -1)
	for y := range g.Map {
		for x := range g.Map[y] {
			g.Map[y][x] = Grass
			if y == 9 || x == 47 {
				g.Map[y][x] = Road
			}
		}
	}

	var sections [3][]Item
	for i := Item(1); i < itemCount; i++ {
		info := i.Info()
		if info.Name == "" {
			continue
		}
		section := 2
		if i.IsGear() {
			section = 0
		} else if info.Heal > 0 {
			section = 1
		}
		sections[section] = append(sections[section], i)
	}
	for section, items := range sections {
		for i, item := range items {
			// Put the normal inventory in one column per section, leaving a row
			// between every stack for labels.
			x, y := i/25, i%25
			if len(items) <= 13 {
				y = i * 2
			}
			p := pt(3+section*15+x, 11+y)
			n := 3
			if item.Info().AmmoStack > 0 {
				n = 80
			}
			g.place(p, item, n)
			g.storeMagazine(p, item, item.Info().Magazine)
		}
	}
	enemies := slices.Sorted(maps.Keys(catalog.enemies))
	for i, kind := range enemies {
		x, y := 50+3*(i%7), 10+3*(i/7)
		if len(enemies) > 63 {
			x, y = 49+i%23, i/23
		}
		g.spawnEnemy(pt(x, y), spawnInfo{Enemy: kind, weapon: catalog.enemies[kind].weapon})
	}
	g.log("Sandbox: gear, supplies, and targets from west to east.")
	g.log("Alt shows item names. F3 toggles fog. F2 opens the start menu.")
	g.log("F4 cycles daylight, night, and underground lighting.")
	return g
}

func (g *Game) IsSandbox() bool { return g.sandbox != nil }

func (g *Game) SandboxMapRevealed() bool {
	return g.IsSandbox() && g.sandbox.revealMap
}

func (g *Game) ToggleSandboxFOV() {
	if g.IsSandbox() {
		g.sandbox.revealMap = !g.sandbox.revealMap
	}
}

func (g *Game) scheduleRespawn(e *Enemy) {
	if g.IsSandbox() {
		// The turn in which the enemy died does not count toward the delay.
		g.sandbox.respawns = append(g.sandbox.respawns, respawn{e.Pos, e.Kind, e.Weapon, g.Turn + 1 + sandboxRespawnDelay})
	}
}

func (g *Game) respawnEnemies() {
	if !g.IsSandbox() || g.Over() {
		return
	}
	pending := g.sandbox.respawns[:0]
	for _, entry := range g.sandbox.respawns {
		if g.Turn < entry.ready || g.Player == entry.at || g.at(entry.at) != nil {
			pending = append(pending, entry)
			continue
		}
		g.Corpses[entry.at.Y][entry.at.X] = ""
		g.spawnEnemy(entry.at, spawnInfo{Enemy: entry.kind, weapon: entry.weapon})
	}
	g.sandbox.respawns = pending
}
