package game

import "sort"

// Examining never changes the player's position, aim or turn.
func (g *Game) ToggleExamine() {
	if g.Cursor != nil {
		g.Cursor = nil
		return
	}
	p := g.Player
	g.Cursor = &p
}

func (g *Game) Look(delta Point) {
	if g.Cursor == nil {
		return
	}
	next := g.Cursor.Add(delta)
	if delta == (Point{}) {
		next = g.Player
	}
	if g.Map.At(next) != 0 {
		*g.Cursor = next
	}
}

func (g *Game) VisibleEnemy(p Point) *Enemy {
	if g.Visible(p) {
		return g.at(p)
	}
	return nil
}

func (g *Game) cycleView() {
	// Scan in reading order to make equal-distance ties predictable.
	var points []Point
	for y := range Height {
		for x := range Width {
			p := pt(x, y)
			if (g.at(p) != nil || g.Ground[p] != (Pack{}) || g.Corpses[y][x] != "") && g.Visible(p) {
				points = append(points, p)
			}
		}
	}
	if len(points) == 0 {
		return
	}
	sort.SliceStable(points, func(i, j int) bool { return Distance(g.Player, points[i]) < Distance(g.Player, points[j]) })
	for i, p := range points {
		if p == *g.Cursor {
			*g.Cursor = points[(i+1)%len(points)]
			return
		}
	}
	*g.Cursor = points[0]
}
