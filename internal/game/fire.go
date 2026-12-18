package game

const (
	fireLifetime = 4
	FireDamage   = 8
)

// Burning terrain leaves passable ash. A direct blast removes planks
// before they can ignite.
func (g *Game) ignite(p Point, ticks uint8) {
	replacement := g.Map.At(p).Info().burn
	if replacement == 0 {
		replacement = Ash
	}
	g.Map[p.Y][p.X] = replacement
	g.Flames[p.Y][p.X] = ticks
}

// Every tile lit by a spreading fire inherits its parent's remaining life.
// Read the old grid to avoid spreading multiple tiles in one turn.
func (g *Game) burn() Effect {
	effect := Effect{}
	before := g.Flames
	for y, row := range before {
		for x, life := range row {
			if life == 0 {
				continue
			}
			p := pt(x, y)
			g.Flames[y][x]--
			// The blast already did damage on its own turn.
			if life == fireLifetime {
				continue
			}
			if life > 1 {
				for _, d := range directions[:4] {
					q := p.Add(d)
					if g.Map.At(q).flammable() && g.rng.Intn(100) < 40 {
						g.ignite(q, life-1)
					}
				}
			}
			damage := FireDamage
			if p == g.Player {
				damage = g.hurtPlayer(damage, "You are burning!")
			} else if e := g.at(p); e != nil {
				damage = min(e.HP, damage)
				g.damage(e, damage)
			} else {
				continue
			}
			effect.Kind = Burn
			effect.Hits = append(effect.Hits, Hit{p, -damage})
		}
	}
	return effect
}
