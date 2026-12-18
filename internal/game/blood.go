package game

import "math/rand"

func (g *Game) bloodRandom() *rand.Rand {
	if g.bloodRNG == nil {
		g.bloodRNG = rand.New(rand.NewSource(0))
	}
	return g.bloodRNG
}

func (g *Game) holdsBlood(p Point) bool {
	t := g.Map.At(p)
	return t.walkable() && !t.IsWater() && !t.stopsRound()
}

func (g *Game) splatterBlood(shot Effect) {
	aim := shot.To
	if shot.Stray {
		aim = shot.rayAim
	}
	p, ok := roundPoint(shot.From, aim, Distance(shot.From, shot.To)+1)
	if !ok || !g.holdsBlood(p) || !g.Map.clear(shot.To, p) {
		return
	}
	rng := g.bloodRandom()
	if rng.Intn(100) < 45 {
		g.Blood[p.Y][p.X] = max(g.Blood[p.Y][p.X], uint8(1+rng.Intn(2)))
	}
}

func (g *Game) poolBlood(at Point) {
	if !g.holdsBlood(at) {
		return
	}
	g.Blood[at.Y][at.X] = 7
	var neighbors [len(directions)]Point
	n := 0
	for _, d := range directions {
		p := at.Add(d)
		if g.holdsBlood(p) && g.Map.clear(at, p) {
			neighbors[n] = p
			n++
		}
	}
	rng := g.bloodRandom()
	rng.Shuffle(n, func(i, j int) {
		neighbors[i], neighbors[j] = neighbors[j], neighbors[i]
	})
	for _, p := range neighbors[:min(n, 2+rng.Intn(3))] {
		g.Blood[p.Y][p.X] = max(g.Blood[p.Y][p.X], uint8(3+rng.Intn(3)))
	}
}
