package game

// continueMiss extends the original ray, preserving its slope and rounding.
// Keep the exact cells so animation never takes a different path to impact.
func (g *Game) continueMiss(shot Effect, damage int) Effect {
	from, aim := shot.From, shot.To
	n := Distance(from, aim)
	shot.Path = Line(from, aim)
	shot.Stray = true
	for i := n + 1; i <= n+8; i++ {
		v := from.Mul(n - i).Add(aim.Mul(i)).Add(pt(n/2, n/2))
		// Division truncates toward zero. Clip before rounding so a ray
		// leaving the north or west edge cannot hit its original target.
		if v.X < 0 || v.Y < 0 {
			break
		}
		p := v.Div(n)
		if g.Map.At(p) == 0 || !g.Map.clear(shot.To, p) {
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
