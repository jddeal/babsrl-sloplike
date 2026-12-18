package game

// Roll the plume once, at detonation. Rendering and overlapping clouds must
// never reroll its shape. Each new cell touches the preceding front.
type cloud struct {
	start, duration int
	rings           [][]Point
}

func (g *Game) newCloud(center Point, radius, duration int) cloud {
	c := cloud{start: g.Turn + 1, duration: duration, rings: make([][]Point, radius)}
	front := []Point{center}
	seen := map[Point]bool{center: true}
	wind := directions[g.rng.Intn(len(directions))]
	for age := range c.rings {
		var next []Point
		for _, from := range front {
			for _, d := range directions {
				p := from.Add(d)
				t := g.Map.At(p)
				if seen[p] || t == 0 || t.opaque() || !g.Map.clear(from, p) {
					continue
				}
				seen[p] = true
				offset := p.Sub(center)
				if offset.X*offset.X+offset.Y*offset.Y > radius*(radius+1) {
					continue
				}
				chance := 74 - age*9 + 12*(d.X*wind.X+d.Y*wind.Y)
				if g.rng.Intn(100) < chance {
					next = append(next, p)
				}
			}
		}
		c.rings[age] = next
		front = next
	}
	c.rings[0] = append(c.rings[0], center)
	return c
}

// Smoke advances on completed turns. Outer wisps disappear first.
func (g *Game) refreshSmoke() {
	if len(g.clouds) == 0 {
		return
	}
	g.Smoke = [Height][Width]uint8{}
	active := g.clouds[:0]
	for _, c := range g.clouds {
		age := max(0, g.Turn-c.start)
		remaining := c.duration - age
		if remaining <= 0 {
			continue
		}
		active = append(active, c)
		n := min(len(c.rings), 1+age, remaining)
		for i, ring := range c.rings[:n] {
			density := min(3, remaining)
			if i > 0 && i == n-1 {
				density = max(1, density-1)
			}
			for _, p := range ring {
				g.Smoke[p.Y][p.X] = max(g.Smoke[p.Y][p.X], uint8(density))
			}
		}
	}
	g.clouds = active
}
