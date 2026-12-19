package game

import (
	"image"
	"math"
	"math/rand"
)

const (
	Width  = 72
	Height = 36
	Sight  = 5
)

type Point = image.Point

var pt = image.Pt
var directions = [...]Point{pt(0, -1), pt(1, 0), pt(0, 1), pt(-1, 0), pt(-1, -1), pt(1, -1), pt(1, 1), pt(-1, 1)}

type Tile byte

const (
	Grass          Tile = '.'
	Sedge          Tile = ','
	Road           Tile = ':'
	Reeds          Tile = '"'
	Water          Tile = '~'
	Bridge         Tile = '='
	Tree           Tile = 'T'
	Wall           Tile = '#'
	Rock           Tile = 'O'
	DryGrass       Tile = ';'
	WoodWall       Tile = '|'
	Door           Tile = 'D'
	Crate          Tile = 'X'
	Ash            Tile = '_'
	RustedVehicle  Tile = 'V'
	WarehouseFloor Tile = '+'
	Campfire       Tile = '^'
	Stash          Tile = '$'
)

type terrainFlags uint8

const (
	flammable terrainFlags = 1 << iota
	destructible
	opaque
	impassable
	water
	smallGlyph
	stopsRounds
)

var terrainTags = map[string]terrainFlags{
	"flammable": flammable, "destructible": destructible, "opaque": opaque,
	"impassable": impassable, "water": water, "small_glyph": smallGlyph, "stops_rounds": stopsRounds,
}

func (t Tile) Info() TerrainInfo  { return catalog.tiles[t] }
func (t Tile) stopsRound() bool   { return catalog.tiles[t].flags&(stopsRounds|opaque) != 0 }
func (t Tile) flammable() bool    { return catalog.tiles[t].flags&flammable != 0 }
func (t Tile) destructible() bool { return catalog.tiles[t].flags&destructible != 0 }
func (t Tile) opaque() bool       { return catalog.tiles[t].flags&opaque != 0 }
func (t Tile) IsWater() bool      { return catalog.tiles[t].flags&water != 0 }
func (t Tile) SmallGlyph() bool   { return catalog.tiles[t].flags&smallGlyph != 0 }
func (t Tile) walkable() bool     { return t != 0 && catalog.tiles[t].flags&impassable == 0 }
func (t Tile) Cover() int         { return catalog.tiles[t].Cover }

type Marsh [Height][Width]Tile

func (m *Marsh) At(p Point) Tile {
	if !p.In(image.Rect(0, 0, Width, Height)) {
		return 0
	}
	return m[p.Y][p.X]
}

func (m *Marsh) step(from, to Point) bool {
	if !m.At(to).walkable() || Distance(from, to) != 1 {
		return false
	}
	return from.X == to.X || from.Y == to.Y ||
		m.At(pt(from.X, to.Y)).allowsCornerStep() || m.At(pt(to.X, from.Y)).allowsCornerStep()
}

// The rounded edges of freestanding obstacles leave room to step past.
func (t Tile) allowsCornerStep() bool { return t.walkable() || t == Rock || t == Tree }

func abs(n int) int           { return max(n, -n) }
func Distance(a, b Point) int { return max(abs(a.X-b.X), abs(a.Y-b.Y)) }

// Line includes both endpoints. Rounding absolute coordinates keeps sight symmetric.
func Line(a, b Point) []Point {
	n := Distance(a, b)
	line := []Point{a}
	for i := 1; i <= n; i++ {
		v := a.Mul(n - i).Add(b.Mul(i)).Add(pt(n/2, n/2))
		line = append(line, v.Div(n))
	}
	return line
}

func (m *Marsh) clear(a, b Point) bool {
	prev := a
	for _, p := range Line(a, b)[1:] {
		if (p != b && m.At(p).opaque()) ||
			(m.At(pt(prev.X, p.Y)).opaque() && m.At(pt(p.X, prev.Y)).opaque()) {
			return false
		}
		prev = p
	}
	return true
}

type distances [Height][Width]int

// One flood from the player supplies routes for every pursuing enemy.
func (m *Marsh) routes(start Point) distances {
	var d distances
	queue := []Point{start}
	d[start.Y][start.X] = 1
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, delta := range directions {
			q := p.Add(delta)
			if m.step(p, q) && d[q.Y][q.X] == 0 {
				d[q.Y][q.X] = d[p.Y][p.X] + 1
				queue = append(queue, q)
			}
		}
	}
	return d
}

func generate(r *rand.Rand, start Point) Marsh {
	var m Marsh
	// Overlapping pools produce irregular banks. A winding causeway
	// crosses the whole map, turning into planks over open water.
	for i := 0; i < 19; i++ {
		cx, cy := r.Intn(Width), r.Intn(Height)
		rx, ry := float64(4+r.Intn(7)), float64(2+r.Intn(4))
		for y := range m {
			for x := range m[y] {
				dx, dy := float64(x-cx)/rx, float64(y-cy)/ry
				d := dx*dx + dy*dy + r.Float64()*.4
				if d < 1 {
					m[y][x] = Water
				} else if d < 1.65 && m[y][x] != Water && r.Intn(3) != 0 {
					m[y][x] = Reeds
				}
			}
		}
	}
	phase := r.Float64() * 6
	bend := 5 + 4*r.Float64()
	for x := range Width {
		mid := start.Y + int(3*math.Sin(float64(x-start.X)/bend))
		for y := range Height {
			if abs(y-mid) <= 1 {
				if m[y][x] == Water || m[y][x] == Reeds {
					m[y][x] = Bridge
				} else {
					m[y][x] = Road
				}
				continue
			}
			if m[y][x] != 0 {
				continue
			}
			grove := math.Sin(float64(x)/4+phase) + math.Cos(float64(y)/2+phase)
			switch v := r.Intn(100); {
			case v < 3:
				m[y][x] = Rock
			case v < 6 || (v < 31 && grove > .85):
				m[y][x] = Tree
			case v < 40:
				m[y][x] = Sedge
			case v < 52 && grove < 0.6:
				m[y][x] = DryGrass
			default:
				m[y][x] = Grass
			}
		}
	}
	// Roofless shacks with breached walls and an opening facing the road.
	for _, base := range []Point{pt(4, 5), pt(43, 4), pt(9, 25), pt(46, 24)} {
		x0, y0 := base.X+r.Intn(7), base.Y+r.Intn(3)
		w, h := 7+r.Intn(4), 4+r.Intn(3)
		door := r.Intn(w-2) + 1
		for y := range h {
			for x := range w {
				t := Grass
				if (x == 0 || y == 0 || x == w-1 || y == h-1) && r.Intn(10) != 0 {
					t = WoodWall
					if x == 0 && y == 0 {
						t = Wall
					}
				}
				if x == door && ((y0 < start.Y && y == h-1) || (y0 > start.Y && y == 0)) {
					t = Door
				}
				if x == 1 && y == 1 {
					t = Crate
				}
				m[y+y0][x+x0] = t
			}
		}
	}
	// A few abandoned crates and dry patches along the causeway.
	for x := 6; x < Width-1; x += 9 {
		for y := 2; y < Height-2; y++ {
			if m[y][x] == Road && m[y-1][x] == Grass && Distance(pt(x, y), start) > 3 {
				m[y-1][x] = Crate
				if m[y-1][x+1] == Grass {
					m[y-1][x+1] = DryGrass
				}
				break
			}
		}
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			m[start.Y+dy][start.X+dx] = Grass
		}
	}
	m[start.Y-1][start.X] = Rock
	m[start.Y-1][start.X+1] = Reeds
	m[start.Y][start.X-1] = Reeds
	return m
}
