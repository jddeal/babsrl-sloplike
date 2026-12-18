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
}

// Numbers finish drifting independently of turn playback.
type Numbers []number

func (ns *Numbers) Add(at game.Point, delta int) {
	if delta == 0 {
		return
	}
	*ns = append(*ns, number{at: at, delta: delta})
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
	if !Animated(e) && len(ns) == 0 {
		return r.overlay, r.overlayBounds
	}
	base := r.RGBA
	r.RGBA, r.drawingOverlay = r.overlay, true
	switch e.Kind {
	case game.Blast:
		tick := Duration(e) - remaining
		r.drawRipples(tick)
		r.burst(e, tick)
	case game.Puff:
		r.burst(e, Duration(e)-remaining)
	case game.Toss:
		p := bullet(e, remaining)
		d := Duration(e)
		p.Y = max(ch/2, p.Y-4*32*(remaining-1)*(d-remaining+1)/(d*d))
		r.center(p.X, p.Y, 22, bg, e.Item.Info().Glyph)
		r.center(p.X, p.Y, 20, gold, e.Item.Info().Glyph)
	case game.Shot:
		p := bullet(e, remaining)
		if !r.visible[p.Y/ch][p.X/cw] {
			break
		}
		r.center(p.X, p.Y, 22, bg, "*")
		r.center(p.X, p.Y, 20, 0xffed93, "*")
	}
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
