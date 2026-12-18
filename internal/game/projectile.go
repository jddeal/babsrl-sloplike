package game

// roundPoint extends Line's rounding past the aim point. Clip before
// rounding so a ray leaving the north or west edge cannot double back.
func roundPoint(from, aim Point, step int) (Point, bool) {
	n := Distance(from, aim)
	v := from.Mul(n - step).Add(aim.Mul(step)).Add(pt(n/2, n/2))
	if n == 0 || v.X < 0 || v.Y < 0 {
		return Point{}, false
	}
	return v.Div(n), true
}

// continueMiss extends the original ray, preserving its slope and rounding.
// Keep the exact cells so animation never takes a different path to impact.
func (g *Game) continueMiss(shot Effect, damage int) Effect {
	from, aim := shot.From, shot.To
	n := Distance(from, aim)
	shot.Path = Line(from, aim)
	shot.Stray = true
	shot.rayAim = aim
	for i := n + 1; i <= n+8; i++ {
		p, ok := roundPoint(from, aim, i)
		if !ok || g.Map.At(p) == 0 || !g.Map.clear(shot.To, p) {
			break
		}
		shot.Path = append(shot.Path, p)
		shot.To = p
		if stopsRound(g.Map.At(p), shot.Item) {
			break
		}
		if e := g.at(p); e != nil {
			shot.Delta = -min(e.HP, damage)
			break
		}
	}
	return shot
}

// Crates and boulders are low enough to shoot over. On a miss into
// cover, a weapon with wood penetration can keep the round travelling.
func stopsRound(t Tile, weapon Item) bool {
	if t.destructible() {
		return !weapon.Info().PenetratesWood
	}
	return t.stopsRound()
}

func (g *Game) missedRound(shot Effect, damage int) Effect {
	line := Line(shot.From, shot.To)
	if len(line) > 2 {
		p := line[len(line)-2]
		if stopsRound(g.Map.At(p), shot.Item) {
			shot.To = p
			shot.Path = line[:len(line)-1]
			return shot
		}
	}
	return g.continueMiss(shot, damage)
}
