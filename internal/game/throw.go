package game

func (g *Game) StartThrow(i Item) {
	g.StartThrowCopy(i, false)
}

func (g *Game) StartThrowCopy(i Item, primary bool) {
	if g.Over() || g.Pack[i] == 0 {
		return
	}
	p := g.Player
	if g.Target != nil && Distance(g.Player, g.Target.Pos) <= i.Info().ThrowRange {
		p = g.Target.Pos
	}
	g.Throwing, g.Cursor = i, &p
	g.throwPrimary = primary
}

func (g *Game) CancelThrow() {
	g.Throwing, g.Cursor = None, nil
	g.throwPrimary = false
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
		return g.Throwing.Info().Landing == "blast" && t.flammable()
	}
	switch g.Throwing.Info().Landing {
	case "smoke", "blast", "light":
		return true
	}
	return !t.IsWater() && p != g.Exit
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
	info := i.Info()
	switch info.Landing {
	case "light":
		if g.ChemLights == nil {
			g.ChemLights = make(map[Point]LightSource)
		}
		g.ChemLights[p] = LightSource{Expires: g.Turn + 1 + info.EffectDuration, Radius: info.EffectRadius}
		g.log("Chem light active for %d turns.", info.EffectDuration)
		return Effect{Kind: Impact, To: p}
	case "blast":
		return g.blast(p, info)
	case "smoke":
		g.log("Smoke rolls across the marsh.")
		// The initial cloud already affects enemies on the throw turn.
		c := g.newCloud(p, info.EffectRadius, info.EffectDuration)
		g.clouds = append(g.clouds, c)
		effect := Effect{Kind: Puff, To: p, Area: c.rings[0]}
		g.makeNoise(&effect, p, 3)
		g.refreshSmoke()
		return effect
	}
	g.log("Threw %s.", i.Info().Name)
	g.place(p, i, 1)
	g.storeMagazine(p, i, toss.loaded)
	impact := Effect{Kind: Impact, To: p}
	g.makeNoise(&impact, p, 2)
	if e := g.at(p); e != nil {
		impact.Delta = -min(e.HP, i.Info().ImpactDamage)
		g.damage(e, -impact.Delta)
	}
	return impact
}

func (g *Game) blast(center Point, info ItemInfo) Effect {
	g.log("RDG-5 explodes!")
	effect := Effect{Kind: Blast, To: center, Area: g.Area(center, info.EffectRadius)}
	g.makeNoise(&effect, center, blastNoise)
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
		if tile.destructible() || tile.Info().blast != 0 {
			broken++
		}
		if replacement := tile.Info().blast; replacement != 0 {
			g.Map[p.Y][p.X] = replacement
		} else if tile.flammable() {
			g.ignite(p, fireLifetime)
			fires++
		}
		if g.Map.At(p).IsWater() {
			g.Blood[p.Y][p.X] = 0
			effect.RippleSources = append(effect.RippleSources, p)
		}
	}
	if lost+broken+fires > 0 {
		g.log("Loot piles lost %d   Wood broken %d   Fires %d", lost, broken, fires)
	}
	for _, p := range effect.Area {
		damage := info.BlastDamage(Distance(p, center))
		if p == g.Player {
			damage = g.hurtPlayer(max(0, damage-g.Armor.Info().Protection), "Caught in the blast.")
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
