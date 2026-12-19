package ui

import (
	"fmt"
	"image"
	"image/draw"

	"stalkerl/internal/game"
)

const numberLife = 42 // 700 ms at 60 ticks per second

type number struct {
	at         game.Point
	delta, age int
	victim     *game.Enemy
	playerHit  bool
	corpse     string
}

// Numbers finish drifting independently of turn playback.
type Numbers []number

func (ns *Numbers) Add(at game.Point, delta int) {
	if delta == 0 {
		return
	}
	*ns = append(*ns, number{at: at, delta: delta})
}

func (ns *Numbers) AddHit(g *game.Game, at game.Point, delta int) {
	if delta >= 0 {
		ns.Add(at, delta)
		return
	}
	n := number{at: at, delta: delta, playerHit: at == g.Player}
	if !n.playerHit && g.Visible(at) {
		n.victim = g.VisibleEnemy(at)
		n.corpse = g.Corpses[at.Y][at.X]
	}
	*ns = append(*ns, n)
}

func (ns *Numbers) Tick() {
	alive := (*ns)[:0]
	for _, n := range *ns {
		n.age++
		if n.age < numberLife {
			alive = append(alive, n)
		}
	}
	*ns = alive
}

func Animated(e game.Effect) bool {
	return e.Kind == game.Shot || e.Kind == game.Toss || e.Kind == game.Blast || e.Kind == game.Puff
}

func Duration(e game.Effect) int {
	switch e.Kind {
	case game.Shot:
		return min(12, max(4, game.Distance(e.From, e.To)))
	case game.Toss:
		return 12
	case game.Flash:
		return 14
	case game.Blast:
		if len(e.RippleSources) > 0 {
			return wetBlastDuration
		}
		return 18
	case game.Puff:
		return 10
	case game.Impact, game.Step:
		return 2
	default:
		return 6
	}
}

// Interpolate between the centers of successive cells on the same ray
// used for line of sight. Even an adjacent shot crosses several frames.
func bullet(e game.Effect, remaining int) image.Point {
	path := e.Path
	if len(path) == 0 {
		path = game.Line(e.From, e.To)
	}
	if len(path) == 1 {
		return cellCenter(e.To)
	}
	duration := Duration(e)
	progress := (duration - remaining + 1) * (len(path) - 1)
	i := min(len(path)-2, progress/duration)
	f := progress - i*duration
	a, b := path[i], path[i+1]
	p := a.Mul(duration - f).Add(b.Mul(f))
	return image.Pt((p.X*cw)/duration+cw/2, (p.Y*ch)/duration+ch/2)
}

// Overlay rasterizes effects into a transparent layer and returns the area
// they occupy. Its image is valid until the next call.
func (r *Renderer) Overlay(e game.Effect, remaining int, ns Numbers) (*image.RGBA, image.Rectangle) {
	if !r.overlayBounds.Empty() {
		draw.Draw(r.overlay, r.overlayBounds, image.Transparent, image.Point{}, draw.Src)
		r.overlayBounds = image.Rectangle{}
	}
	if !Animated(e) && len(ns) == 0 && len(r.alertFlashes) == 0 {
		return r.overlay, r.overlayBounds
	}
	base := r.RGBA
	r.RGBA, r.drawingOverlay = r.overlay, true
	if r.run == nil || !r.run.NVGBlinded() {
		r.drawEffect(e, remaining)
	}
	r.drawAlertFlashes()
	r.drawHitPulses(ns)
	var occupied []image.Rectangle
	for i := len(ns) - 1; i >= 0; i-- {
		n := ns[i]
		if !r.visible[n.at.Y][n.at.X] {
			continue
		}
		pos := cellCenter(n.at)
		x := max(21, min(side-21, pos.X))
		y := pos.Y
		step := -21
		if y < 62 {
			step = 21
		}
		y += step + step*n.age/numberLife
		rect := image.Rect(x-21, y-10, x+21, y+10)
		for _, other := range occupied {
			if rect.Overlaps(other) {
				rect = rect.Add(image.Pt(0, step))
			}
		}
		if rect.Min.Y < 0 || rect.Max.Y > logY || rect.Overlaps(r.examinePanel) {
			continue
		}
		occupied = append(occupied, rect)
		c := red
		if n.delta > 0 {
			c = green
		}
		if n.age > 30 {
			c = c.scale(100 - (n.age-30)*6)
		}
		r.fill(rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy(), bg)
		r.center(x, rect.Min.Y+10, 20, c, fmt.Sprintf("%+d", n.delta))
	}
	r.RGBA, r.drawingOverlay = base, false
	return r.overlay, r.overlayBounds
}

func (r *Renderer) drawEffect(e game.Effect, remaining int) {
	switch e.Kind {
	case game.Blast, game.Puff:
		tick := Duration(e) - remaining
		if e.Kind == game.Blast {
			r.drawRipples(tick)
		}
		r.burst(e, tick)
	case game.Toss:
		p := bullet(e, remaining)
		d := Duration(e)
		p.Y = max(ch/2, p.Y-4*32*(remaining-1)*(d-remaining+1)/(d*d))
		r.center(p.X, p.Y, 22, bg, e.Item.Info().Glyph)
		r.center(p.X, p.Y, 20, gold, e.Item.Info().Glyph)
	case game.Shot:
		r.drawMuzzleFlash(e, Duration(e)-remaining)
		p := bullet(e, remaining)
		if !r.visible[p.Y/ch][p.X/cw] {
			return
		}
		r.center(p.X, p.Y, 22, bg, "*")
		r.center(p.X, p.Y, 20, 0xffed93, "*")
	}
}

func (r *Renderer) drawHitPulses(ns Numbers) {
	if r.run == nil {
		return
	}
	wave := [...]int{92, 88, 75, 61, 48, 37, 28, 25, 37, 48, 42, 32, 22, 12}
	for _, n := range ns {
		if n.age >= len(wave) {
			continue
		}
		p := n.at
		glyph, size, fg, background := "%", 18, ink(0xca7361), ink(0x421b20)
		switch {
		case n.playerHit:
			p = r.run.Player
			if r.run.HP > 0 {
				glyph, size, fg, background = "@", 22, bg, gold
				if r.run.Flames[p.Y][p.X] > 0 {
					fg, background = white, 0xa33c1b
				}
			}
		case n.victim != nil:
			p = n.victim.Pos
			if n.victim.HP > 0 {
				info := n.victim.Info()
				glyph, size, fg, background = info.Glyph, 20, ink(info.Color), ink(info.Background)
			}
		case n.corpse == "" || r.run.Corpses[p.Y][p.X] != n.corpse || r.run.VisibleEnemy(p) != nil:
			continue
		}
		if !r.visible[p.Y][p.X] || cellRect(p).Overlaps(r.examinePanel) {
			continue
		}
		strength := wave[n.age]
		r.drawCell(p, glyph, size, fg.blend(0xffe4d8, strength), background.blend(0xb83335, strength))
	}
}

func (r *Renderer) drawMuzzleFlash(e game.Effect, age int) {
	if r.run == nil || age < 0 || age >= 5 {
		return
	}
	for _, p := range e.Muzzle {
		if cellRect(p).Overlaps(r.examinePanel) {
			continue
		}
		tile := r.run.Map.At(p)
		style := terrainStyle(tile)
		glyph, size := terrainGlyph(tile), terrainSize(tile)
		for _, enemy := range r.run.Enemies {
			if enemy.Pos == p {
				glyph, size = enemy.Info().Glyph, 20
				break
			}
		}
		if p == r.run.Player {
			glyph, size = "@", 22
		}
		strength := 78 - 12*age
		if p == e.From {
			strength += 16
		}
		fg := style.fg.blend(0x322316, strength)
		background := style.bg.blend(0xffd38a, strength)
		r.drawCell(p, glyph, size, fg, background)
	}
}

// The flash travels out one ring at a time. Embers fade behind it.
func (r *Renderer) burst(e game.Effect, tick int) {
	for _, p := range e.Area {
		age := tick - 3*game.Distance(p, e.To)
		if age < 0 {
			continue
		}
		if e.Kind == game.Puff {
			if age < 6 {
				r.drawCell(p, "o", 18, white.scale(100-6*age), 0x445251)
			}
			continue
		}
		if _, wet := r.ripples[p]; wet {
			continue
		}
		switch {
		case age < 3:
			r.drawCell(p, "*", 22, white, 0xc35926)
		case age < 7:
			s := []string{"+", "*", "x"}[(p.X+p.Y+age/2)%3]
			r.drawCell(p, s, 20, gold, 0x813123)
		case age < 12:
			r.drawCell(p, ".", 20, red.scale(150-age*8), 0x392422)
		}
	}
}
