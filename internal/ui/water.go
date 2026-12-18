package ui

import (
	"image"
	"math"
)

type waterTile struct {
	style tileStyle
	glyph string
}

// Two slow, intersecting ripples light up occasional groups of tildes.
// Only the glyph color changes. Terrain and gameplay RNG are untouched.
func (r *Renderer) drawWater(p image.Point, base tileStyle, glyph string) {
	x, y := float64(p.X), float64(p.Y)
	t := float64(r.phase) * 2 * math.Pi / 240
	wave := math.Sin(.68*x+1.27*y-9*t) + math.Sin(.26*x-1.71*y-5*t)
	shine := max(0.0, wave-0.75)
	brightness := 100 + int(wave*5+shine*shine*30)
	r.drawCell(p, glyph, 18, base.fg.scale(brightness), base.bg)
}

// Shimmer updates the cached terrain between turns, including the margin
// around the inventory. No simulation or HUD redraw is needed.
func (r *Renderer) Shimmer() image.Rectangle {
	var changed image.Rectangle
	r.phase = (r.phase + 1) % 240
	for p, base := range r.water {
		r.drawWater(p, base.style, base.glyph)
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
