package game

const (
	gunshotNoise = 18
	blastNoise   = 18
	searchTurns  = 6
)

func (e *Enemy) Alerted() bool { return e.alert }

func (g *Game) notice(e *Enemy, at Point) bool {
	fresh := !e.alert
	e.alert = true
	e.lastKnown = at
	e.alertUntil = g.Turn + searchTurns
	return fresh
}

func (g *Game) makeNoise(effect *Effect, at Point, radius int) {
	g.LastNoise = radius
	for _, e := range g.Enemies {
		dist := Distance(at, e.Pos)
		if dist > radius || (dist > radius/2 && !g.Map.clear(at, e.Pos)) {
			continue
		}
		if g.notice(e, at) && g.InFieldOfView(e.Pos) {
			effect.Alerts = append(effect.Alerts, e)
		}
	}
}

func (g *Game) footstepNoise(tile Tile) int {
	radius := 4
	if g.Crouched {
		radius = 1
	}
	switch tile {
	case Bridge:
		radius += 2
	case Reeds, Sedge:
		radius = max(0, radius-1)
	}
	if tile.Info().opens != 0 {
		radius += 3
	}
	return radius
}

func (g *Game) enemySeesPlayer(e *Enemy) bool {
	radius := Sight
	if g.Crouched {
		radius = 2
		if g.lighting != Daylight {
			radius--
		}
	}
	if g.LampActive() || g.Light[g.Player.Y][g.Player.X] != Dark {
		radius += 3
	}
	if e.alert {
		radius += 2
	}
	return Distance(e.Pos, g.Player) <= radius && g.clearView(e.Pos, g.Player)
}
