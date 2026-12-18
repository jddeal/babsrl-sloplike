package game

const (
	BlastRadius   = 2
	SmokeRadius   = 3
	SmokeDuration = 9
)

func BlastDamage(distance int) int {
	return max(0, 48-16*distance)
}

func (g *Game) StartThrow(i Item) {
	if g.Over() || g.Pack[i] == 0 {
		return
	}
	p := g.Player
	if g.Target != nil && Distance(g.Player, g.Target.Pos) <= i.Info().ThrowRange {
		p = g.Target.Pos
	}
	g.Throwing, g.Cursor = i, &p
}

func (g *Game) CancelThrow() {
	g.Throwing, g.Cursor = None, nil
}

// ThrowProblem is shared by the aiming preview and the turn validator.
func (g *Game) ThrowProblem(p Point) string {
	switch {
	case p == g.Player:
		return "Choose a landing tile"
	case Distance(p, g.Player) > g.Throwing.Info().ThrowRange:
		return "Out of range"
	case g.Map.At(p) == 0:
		return "Off map"
	}
	if !g.Visible(p) {
		return ""
	}
	if !g.canLand(p) {
		if g.Map.At(p).Cover() > 0 {
			return "Blocked landing"
		}
		return "Cannot recover item"
	}
	return ""
}

func (g *Game) canLand(p Point) bool {
	t := g.Map.At(p)
	if t.Cover() > 0 {
		return g.Throwing == RDG5 && t.flammable()
	}
	switch g.Throwing {
	case RDG1, RDG5, ChemLight:
		return true
	}
	return t != Water && p != g.Exit
}

// Area clips a rounded footprint to terrain, including closed corners.
func (g *Game) Area(center Point, radius int) []Point {
	var cells []Point
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			p := center.Add(pt(dx, dy))
			t := g.Map.At(p)
			if dx*dx+dy*dy <= radius*(radius+1) && t != 0 && (!t.opaque() || t.flammable()) && g.Map.clear(center, p) {
				cells = append(cells, p)
			}
		}
	}
	return cells
}

func (g *Game) land(toss Effect) Effect {
	p, i := toss.To, toss.Item
	switch i {
	case ChemLight:
		if g.ChemLights == nil {
			g.ChemLights = make(map[Point]int)
		}
		g.ChemLights[p] = g.Turn + 1 + ChemDuration
		g.log("Chem light active for %d turns.", ChemDuration)
		return Effect{Kind: Impact, To: p}
	case RDG5:
		return g.blast(p)
	case RDG1:
		g.log("Smoke rolls across the marsh.")
		// The initial cloud already affects enemies on the throw turn.
		c := g.newCloud(p)
		g.clouds = append(g.clouds, c)
		g.refreshSmoke()
		return Effect{Kind: Puff, To: p, Area: c.rings[0]}
	}
	g.log("Threw %s.", i.Info().Name)
	g.place(p, i, 1)
	g.storeMagazine(p, i, toss.loaded)
	impact := Effect{Kind: Impact, To: p}
	if e := g.at(p); e != nil {
		e.alert = true
		impact.Delta = -min(e.HP, i.Info().ImpactDamage)
		g.damage(e, -impact.Delta)
	}
	return impact
}

func (g *Game) blast(center Point) Effect {
	g.log("RDG-5 explodes!")
	effect := Effect{Kind: Blast, To: center, Area: g.Area(center, BlastRadius)}
	for _, e := range g.Enemies {
		if Distance(e.Pos, center) <= 18 {
			e.alert = true
		}
	}
	// Freeze the footprint before breaking walls. A wall still shields
	// the tile behind it from the impact that knocks it down.
	lost, broken, fires := 0, 0, 0
	for _, p := range effect.Area {
		delete(g.ChemLights, p)
		if _, ok := g.Ground[p]; ok {
			delete(g.Ground, p)
			delete(g.magazines, p)
			lost++
		}
		tile := g.Map.At(p)
		if tile.destructible() || tile == Bridge {
			broken++
		}
		if tile == Bridge {
			// Blown-out planks expose the water below.
			g.Map[p.Y][p.X] = Water
		} else if tile.flammable() {
			g.ignite(p, fireLifetime)
			fires++
		}
	}
	if lost+broken+fires > 0 {
		g.log("Loot piles lost %d   Wood broken %d   Fires %d", lost, broken, fires)
	}
	for _, p := range effect.Area {
		damage := BlastDamage(Distance(p, center))
		if p == g.Player {
			damage = min(g.HP, damage-g.Armor.Info().Protection)
			g.HP -= damage
			g.healthLog(-damage, "Caught in the blast.")
		} else if e := g.at(p); e != nil {
			damage = min(e.HP, damage)
			g.damage(e, damage)
		} else {
			continue
		}
		effect.Hits = append(effect.Hits, Hit{p, -damage})
	}
	return effect
}

// PreviewThrow only accounts for obstacles currently in sight.
func (g *Game) PreviewThrow(aim Point) []Point {
	return g.throwPath(aim, true)
}

func (g *Game) throwPath(aim Point, preview bool) []Point {
	known := func(p Point) bool { return !preview || g.Visible(p) }
	blocked := func(p Point) bool { return known(p) && g.Map.At(p).Cover() > 0 }
	path := Line(g.Player, aim)
	last := 0
	for i := 1; i < len(path); i++ {
		prev, q := path[i-1], path[i]
		if prev.X != q.X && prev.Y != q.Y && blocked(pt(prev.X, q.Y)) && blocked(pt(q.X, prev.Y)) {
			break
		}
		if !known(q) {
			last = i
			continue
		}
		// Fly over water, but keep dropped gear on the last recoverable tile.
		if g.canLand(q) {
			last = i
		}
		if g.Map.At(q).Cover() > 0 || g.at(q) != nil {
			break
		}
	}
	return path[:last+1]
}
