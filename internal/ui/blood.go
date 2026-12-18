package ui

import "image"

func (r *Renderer) drawBlood(p image.Point, glyph string, size int, base tileStyle, amount int, corpse bool) {
	base.bg = base.bg.blend(0x421b20, amount*13)
	if !corpse {
		base.fg = base.fg.blend(0x9a453f, 12+amount*7)
	}
	r.drawCell(p, glyph, size, base.fg, base.bg)

	speck := ink(0xa84742).scale(95 - amount*3)
	if r.ShowLoot || r.ShowCover {
		speck = speck.gray()
	}
	cell := cellRect(p)
	pattern := (p.X*53 + p.Y*31 + p.X*p.Y*7) % 13
	for i := range min(amount+1, 4) {
		x := cell.Min.X + 2 + (pattern+i*5)%(cw-5)
		y := cell.Min.Y + 2 + (pattern*3+i*7)%(ch-5)
		r.fill(x, y, 1+(pattern+i)%2, 2, speck)
	}
}
