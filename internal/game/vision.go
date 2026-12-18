package game

import "math"

type Light uint8

const (
	Dark Light = iota
	Glow
	Firelight
	FlashGlow
)

const FireRadius = 4

type LightSource struct {
	Expires, Radius int
}

func (g *Game) SightRange() int { return max(Sight, g.Head.Info().Vision) }

// A light can extend sight, but neither the light nor the observer sees
// through a solid obstacle or a smoke screen.
func (g *Game) clearView(from, to Point) bool {
	if !g.Map.clear(from, to) {
		return false
	}
	if from != to && len(g.clouds) > 0 {
		for _, p := range Line(from, to) {
			if g.Smoke[p.Y][p.X] > 0 {
				return false
			}
		}
	}
	return true
}

func (g *Game) Visible(p Point) bool {
	return (g.SandboxMapRevealed() && g.Map.At(p) != 0) || g.InFieldOfView(p)
}

func (g *Game) InFieldOfView(p Point) bool {
	if g.Map.At(p) == 0 {
		return false
	}
	return (Distance(g.Player, p) <= g.SightRange() || g.Light[p.Y][p.X] != Dark) && g.clearView(g.Player, p)
}

func (g *Game) illuminate(source Point, r int, light Light) {
	for y := max(0, source.Y-r); y <= min(Height-1, source.Y+r); y++ {
		for x := max(0, source.X-r); x <= min(Width-1, source.X+r); x++ {
			dx, dy := x-source.X, y-source.Y
			if dx*dx+dy*dy <= r*(r+1) && g.clearView(source, pt(x, y)) {
				strength := uint8(100)
				if light != FlashGlow {
					distance := math.Hypot(float64(dx), float64(dy))
					strength = uint8(100 - 80*distance/float64(r+1))
				}
				if strength > g.LightStrength[y][x] ||
					(strength == g.LightStrength[y][x] && light > g.Light[y][x]) {
					g.Light[y][x], g.LightStrength[y][x] = light, strength
				}
			}
		}
	}
}

func (g *Game) relight() {
	g.Light = [Height][Width]Light{}
	g.LightStrength = [Height][Width]uint8{}
	for p, source := range g.ChemLights {
		if source.Expires <= g.Turn {
			delete(g.ChemLights, p)
			continue
		}
		g.illuminate(p, source.Radius, Glow)
	}
	for y, row := range g.Flames {
		for x, life := range row {
			if life > 0 {
				g.illuminate(pt(x, y), FireRadius, Firelight)
			}
		}
	}
}

// The world is still intact during this effect. Detonation is deferred
// until the flash has been displayed, just like a shot awaiting impact.
func (g *Game) flash(toss Effect) Effect {
	toss.Kind = Flash
	g.illuminate(toss.To, toss.Item.Info().EffectRadius, FlashGlow)

	return toss
}

func (g *Game) SmokeVisible(p Point) bool {
	return g.SandboxMapRevealed() || (Distance(g.Player, p) <= g.SightRange() || g.Light[p.Y][p.X] != Dark) && g.Map.clear(g.Player, p)
}
