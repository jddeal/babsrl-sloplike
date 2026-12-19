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

type Lighting uint8

const (
	Daylight Lighting = iota
	Night
	Underground
)

func (l Lighting) String() string {
	switch l {
	case Night:
		return "Night"
	case Underground:
		return "Underground"
	default:
		return "Daylight"
	}
}

func (g *Game) Lighting() Lighting { return g.lighting }

func (g *Game) SetLighting(lighting Lighting) {
	if g.lighting != lighting {
		g.waitSight = 0
		g.surveyed = [Height][Width]float64{}
	}
	g.lighting = lighting
	if g.Target != nil && !g.InFieldOfView(g.Target.Pos) {
		g.Target = nil
	}
}

func (g *Game) NightVisionActive() bool { return g.Head == NVGs && g.lighting != Daylight }
func (g *Game) NVGBlinded() bool        { return g.Head == NVGs && g.lighting == Daylight }
func (g *Game) LampActive() bool        { return g.Head == Headlamp && g.lighting != Daylight }

func binocularSight() float64 {
	if vision := Binoculars.Info().Vision; vision > 0 {
		return float64(vision)
	}
	return 2 * Sight
}

func (g *Game) SightRange() float64 {
	base := g.SightRangeWith(g.Head)
	if base == 0 {
		return 0
	}
	return max(base, min(binocularSight(), base+float64(g.waitSight)))
}

func (g *Game) SightRangeWith(head Item) float64 {
	r := float64(Sight)
	if g.lighting != Daylight {
		r /= 2
	}
	switch head {
	case Headlamp:
		return Sight
	case NVGs:
		if g.lighting == Daylight {
			return 0
		}
	case Binoculars:
		if g.lighting != Daylight {
			return r
		}
	}
	return max(r, float64(head.Info().Vision))
}

func (g *Game) withinSight(p Point) bool {
	return inRadius(g.Player, p, max(g.SightRange(), g.surveyed[p.Y][p.X]))
}

func inRadius(from, to Point, radius float64) bool {
	d := to.Sub(from)
	return float64(d.X*d.X+d.Y*d.Y) <= radius*radius
}

func (g *Game) recordSurvey() {
	if g.waitSight == 0 || g.NVGBlinded() {
		return
	}
	base, radius := g.SightRangeWith(g.Head), g.SightRange()
	r := int(radius)
	for y := max(0, g.Player.Y-r); y <= min(Height-1, g.Player.Y+r); y++ {
		for x := max(0, g.Player.X-r); x <= min(Width-1, g.Player.X+r); x++ {
			p := pt(x, y)
			if !inRadius(g.Player, p, base) && inRadius(g.Player, p, radius) && g.Map.At(p) != 0 && g.clearView(g.Player, p) {
				g.surveyed[y][x] = max(g.surveyed[y][x], radius)
			}
		}
	}
}

func (g *Game) trimSurvey() {
	for y, row := range g.surveyed {
		for x, radius := range row {
			if radius > 0 && !inRadius(g.Player, pt(x, y), radius) {
				g.surveyed[y][x] = 0
			}
		}
	}
}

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
	return (!g.NVGBlinded() && g.SandboxMapRevealed() && g.Map.At(p) != 0) || g.InFieldOfView(p)
}

func (g *Game) InFieldOfView(p Point) bool {
	if g.Map.At(p) == 0 {
		return false
	}
	if g.NVGBlinded() {
		return p == g.Player
	}
	return (g.withinSight(p) || g.Light[p.Y][p.X] != Dark) && g.clearView(g.Player, p)
}

// Muzzle light is playback data. It reveals a brief view from the player's
// position without changing targeting, light sources, or terrain memory.
func (g *Game) muzzleFlash(from Point) []Point {
	if g.NVGBlinded() {
		return nil
	}
	var cells []Point
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			p := from.Add(pt(dx, dy))
			if g.Map.At(p) != 0 && g.clearView(from, p) && g.clearView(g.Player, p) {
				cells = append(cells, p)
			}
		}
	}
	return cells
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
			if life > 0 || g.Map[y][x] == Campfire {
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
	return !g.NVGBlinded() && g.Map.At(p) != 0 && (g.SandboxMapRevealed() ||
		(g.withinSight(p) || g.Light[p.Y][p.X] != Dark) && g.Map.clear(g.Player, p))
}
