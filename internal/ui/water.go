package ui

import (
	"image"
	"math"

	"stalkerl/internal/game"
)

const (
	shimmerCycle     = 240
	wetBlastDuration = 30
)

type waterTile struct {
	style tileStyle
	glyph string
}

// Broad currents shift the water between blue and green, with a narrow
// crest where the two waves meet.
func (r *Renderer) waterStyle(p image.Point, base tileStyle) tileStyle {
	x, y := float64(p.X), float64(p.Y)
	t := float64(r.phase) * 2 * math.Pi / shimmerCycle
	current := math.Sin(.44*x + .59*y - 5*t + .7*math.Sin(.27*y+3*t))
	cross := math.Sin(.81*x - .32*y + 4*t)
	crest := max(0, .72*current+.28*cross-.3)
	fg := base.fg.scale(88+int(15*current)).blend(0xa0dfcb, int(85*crest*crest))
	bg := base.bg.blend(0x1b494f, int(16+12*current+4*cross))
	return tileStyle{fg, bg}
}

func (r *Renderer) drawWater(p image.Point, tile waterTile) {
	style := r.waterStyle(p, tile.style)
	r.drawCell(p, tile.glyph, 18, style.fg, style.bg)
}

// Seed water reached by the blast, then carry the wave through the pool.
// Diagonals take longer and can't jump across two dry banks.
func rippleArrivals(m *game.Marsh, e game.Effect) map[image.Point]int {
	if e.Kind != game.Blast || len(e.RippleSources) == 0 {
		return nil
	}
	arrivals := make(map[image.Point]int)
	var queue []image.Point
	for _, p := range e.RippleSources {
		d := p.Sub(e.To)
		arrivals[p] = int(math.Round(3 * math.Hypot(float64(d.X), float64(d.Y))))
		queue = append(queue, p)
	}
	for head := 0; head < len(queue); head++ {
		p := queue[head]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				q := p.Add(image.Pt(dx, dy))
				if q == p || !m.At(q).IsWater() {
					continue
				}
				tick := arrivals[p] + 3
				if dx != 0 && dy != 0 {
					if !m.At(image.Pt(p.X, q.Y)).IsWater() && !m.At(image.Pt(q.X, p.Y)).IsWater() {
						continue
					}
					tick++
				}
				old, found := arrivals[q]
				if tick <= wetBlastDuration-10 && (!found || tick < old) {
					arrivals[q] = tick
					queue = append(queue, q)
				}
			}
		}
	}
	return arrivals
}

func (r *Renderer) drawRipples(tick int) {
	wave := [...]int{18, 64, 48, 25, -22, -32, -14, 16, 23, 15, 6}
	for p, arrival := range r.ripples {
		tile, exposed := r.water[p]
		age := tick - arrival
		if !exposed || age < 0 || age >= len(wave) {
			continue
		}
		strength := wave[age] * (26 - min(20, arrival)) / 26
		style := r.waterStyle(p, tile.style)
		if strength > 0 {
			style.fg = style.fg.blend(0xc5fff7, strength)
			style.bg = style.bg.blend(0x437e88, strength)
		} else {
			style.fg = style.fg.scale(100 + strength)
			style.bg = style.bg.scale(100 + strength)
		}
		r.drawCell(p, tile.glyph, 18, style.fg, style.bg)
	}
}

// Shimmer updates the cached terrain between turns, including the margin
// around the inventory. No simulation or HUD redraw is needed.
func (r *Renderer) Shimmer() image.Rectangle {
	var changed image.Rectangle
	r.phase = (r.phase + 1) % shimmerCycle
	for p, base := range r.water {
		r.drawWater(p, base)
		changed = changed.Union(cellRect(p))
	}
	for p, life := range r.fires {
		r.drawFire(p, life)
		changed = changed.Union(cellRect(p))
	}
	return changed
}

func (r *Renderer) drawFire(p image.Point, life uint8) {
	n := (p.X*3 + p.Y*7 + r.phase/2) % 5
	r.drawCell(p, "^", 18, gold.scale(75+n*10), ink(0xad351a).scale(43+int(life)*9+6*n))
}

// Keep animated tiles from repainting over inventory windows and loot labels.
func (r *Renderer) hideShimmer(window image.Rectangle) {
	for p := range r.fires {
		if cellRect(p).Overlaps(window) {
			delete(r.fires, p)
		}
	}
	for p := range r.water {
		if cellRect(p).Overlaps(window) {
			delete(r.water, p)
		}
	}
}
