package ui

import "stalkerl/internal/game"

const alertFlashLife = 18

type alertFlash struct {
	enemy *game.Enemy
	age   int
}

func (r *Renderer) FlashAlerts(enemies []*game.Enemy) {
	for _, e := range enemies {
		r.alertFlashes = append(r.alertFlashes, alertFlash{enemy: e})
	}
}

// Keep redrawing on the last tick so the original actor is restored.
func (r *Renderer) TickAlerts() bool {
	active := len(r.alertFlashes) > 0
	alive := r.alertFlashes[:0]
	for _, f := range r.alertFlashes {
		f.age++
		if f.age < alertFlashLife {
			alive = append(alive, f)
		}
	}
	r.alertFlashes = alive
	return active
}

func (r *Renderer) drawAlertFlashes() {
	for _, f := range r.alertFlashes {
		e, p := f.enemy, f.enemy.Pos
		if e.HP <= 0 || !r.visible[p.Y][p.X] || cellRect(p).Overlaps(r.examinePanel) || f.age/4%2 != 0 {
			continue
		}
		r.drawCell(p, e.Info().Glyph, 20, bg, 0xffb344)
	}
}
