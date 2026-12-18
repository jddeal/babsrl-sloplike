package ui

import (
	"fmt"
	"image"
	"slices"

	"golang.org/x/image/font"

	"stalkerl/internal/game"
)

type lootLabel struct {
	at    image.Point
	name  string
	color ink
}

func lootMarker(pile game.Pack, corpse string) (glyph, name string, c ink) {
	items := pile.List()
	if len(items) == 0 {
		return "%", corpse + " (empty)", dim
	}
	name = items[0].Info().Name
	if n := pile[items[0]]; n > 1 {
		name += fmt.Sprintf(" x%d", n)
	}
	if len(items) > 1 {
		name += fmt.Sprintf(" +%d", len(items)-1)
	}
	if corpse != "" {
		return "%", name, gold
	}
	return items[0].Info().Glyph, name, cyan
}

func (r *Renderer) highlights(g *game.Game) {
	var labels []lootLabel
	var occupied []image.Rectangle
	for y, row := range g.Map {
		for x, t := range row {
			p := image.Pt(x, y)
			if !r.visible[y][x] || p == g.Exit {
				continue
			}
			corpse, pile := g.Corpses[y][x], g.Ground[p]
			glyph, size, c := terrainGlyph(t), 18, gold
			if r.ShowLoot && (corpse != "" || pile != (game.Pack{})) {
				var name string
				glyph, name, c = lootMarker(pile, corpse)
				size = 20
				labels = append(labels, lootLabel{p, name, c})
			} else if r.ShowCover && t.Cover() > 0 {
				if t.Cover() == 2 {
					c = green
				}
			} else {
				continue
			}
			occupied = append(occupied, cellRect(p))
			// Keep the actor or cursor glyph readable over a pile.
			if p == g.Player || g.VisibleEnemy(p) != nil || (g.Cursor != nil && *g.Cursor == p) {
				continue
			}
			delete(r.water, p)
			delete(r.fires, p)
			r.paintCell(p, glyph, size, bg, c)
		}
	}
	if len(labels) == 0 {
		return
	}
	occupied = append(occupied, cellRect(g.Player))
	if g.Visible(g.Exit) {
		occupied = append(occupied, cellRect(g.Exit))
	}
	for _, e := range g.Enemies {
		if g.Visible(e.Pos) {
			occupied = append(occupied, cellRect(e.Pos))
		}
	}
	if g.Cursor != nil {
		cursor := cellRect(*g.Cursor)
		cursor.Min.X -= cw
		cursor.Max.X += cw
		occupied = append(occupied, cursor)
	}
	for _, label := range labels {
		width := font.MeasureString(r.faces[14], label.name).Ceil() + 10
		box, link := labelBox(label.at, width, occupied)
		if box.Empty() {
			continue
		}
		if !link.Empty() {
			occupied = append(occupied, link)
			r.hideShimmer(link)
			center := cellCenter(label.at).X
			r.fill(center-1, link.Min.Y, 2, link.Dy(), label.color)
			x := min(center-1, box.Max.X)
			r.fill(x, box.Min.Y+ch/2-1, cw/2+1, 2, label.color)
		}
		occupied = append(occupied, box)
		r.hideShimmer(box)
		r.fill(box.Min.X, box.Min.Y, box.Dx(), box.Dy(), 0x101010)
		r.text(box.Min.X+5, box.Min.Y+ch/2, 14, label.color, label.name)
	}
}

// Prefer either side of the item. On other rows, connect the label to
// the tile with a short line whenever the intervening space is clear.
func labelBox(p image.Point, width int, occupied []image.Rectangle) (image.Rectangle, image.Rectangle) {
	cell := cellRect(p)
	var fallback image.Rectangle
	for dy := 0; dy < game.Height; dy++ {
		for _, y := range []int{cell.Min.Y - dy*ch, cell.Min.Y + dy*ch} {
			for _, left := range []int{cell.Max.X, cell.Min.X - width} {
				box := image.Rect(left, y, left+width, y+ch)
				if !box.In(image.Rect(0, 0, side, logY)) || slices.ContainsFunc(occupied, box.Overlaps) {
					continue
				}
				if dy == 0 {
					return box, image.Rectangle{}
				}
				link := image.Rect(cell.Min.X, cell.Max.Y, cell.Max.X, box.Min.Y+ch/2+1)
				if y < cell.Min.Y {
					link = image.Rect(cell.Min.X, box.Min.Y+ch/2-1, cell.Max.X, cell.Min.Y)
				}
				if !slices.ContainsFunc(occupied, link.Overlaps) {
					return box, link
				}
				if fallback.Empty() {
					fallback = box
				}
			}
		}
		if !fallback.Empty() {
			break
		}
	}
	return fallback, image.Rectangle{}
}
