// Package ui draws a fixed-size ASCII terminal. Rendering into a cached frame
// keeps idle turns cheap and lets us exercise the HUD without a graphics driver.
package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"stalkerl/internal/game"
)

const (
	Width  = 1280
	Height = 800
	cw     = 14
	ch     = 20
	side   = game.Width * cw
	logY   = game.Height * ch
	left   = side + 14
	right  = Width - 14
)

type ink uint32

const (
	bg    ink = 0x0b1011
	panel ink = 0x131c1c
	soft  ink = 0x1b2928
	line  ink = 0x425550
	dim   ink = 0x91a49d
	white ink = 0xe6e9d8
	gold  ink = 0xffc568
	green ink = 0x82d598
	cyan  ink = 0x82e7eb
	red   ink = 0xff7767
)

func (c ink) color() color.RGBA { return color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255} }
func (c ink) scale(n int) ink {
	v := c.color()
	f := func(b byte) ink { return ink(min(255, int(b)*n/100)) }
	return f(v.R)<<16 | f(v.G)<<8 | f(v.B)
}

type Renderer struct {
	*image.RGBA
	faces               map[int]font.Face
	overlay             *image.RGBA
	overlayBounds       image.Rectangle
	drawingOverlay      bool
	water               map[image.Point]tileStyle
	phase               int
	ShowLoot, ShowCover bool
	run                 *game.Game
	remembered          game.Marsh
	visible             [game.Height][game.Width]bool
	examinePanel        image.Rectangle
	fires               map[image.Point]uint8
}

func New() *Renderer {
	bounds := image.Rect(0, 0, Width, Height)
	r := &Renderer{RGBA: image.NewRGBA(bounds), faces: make(map[int]font.Face), overlay: image.NewRGBA(bounds), water: make(map[image.Point]tileStyle), fires: make(map[image.Point]uint8)}
	for _, size := range []int{14, 16, 18, 20, 22, 26} {
		data := gomonobold.TTF
		if size == 16 {
			data = gomono.TTF
		}
		tt, err := opentype.Parse(data)
		if err != nil {
			panic(err)
		}
		face, err := opentype.NewFace(tt, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			panic(err)
		}
		r.faces[size] = face
	}
	return r
}
func (r *Renderer) fill(x, y, w, h int, c ink) {
	rect := image.Rect(x, y, x+w, y+h)
	if r.drawingOverlay {
		r.overlayBounds = r.overlayBounds.Union(rect.Intersect(r.Bounds()))
	}
	draw.Draw(r.RGBA, rect, image.NewUniform(c.color()), image.Point{}, draw.Src)
}
func (r *Renderer) text(x, y, size int, c ink, s string) {
	d := font.Drawer{Dst: r.RGBA, Src: image.NewUniform(c.color()), Face: r.faces[size], Dot: fixed.P(x, y+size*3/8)}
	if r.drawingOverlay {
		bounds, _ := d.BoundString(s)
		rect := image.Rect(bounds.Min.X.Floor(), bounds.Min.Y.Floor(), bounds.Max.X.Ceil(), bounds.Max.Y.Ceil())
		r.overlayBounds = r.overlayBounds.Union(rect.Inset(-1).Intersect(r.Bounds()))
	}
	d.DrawString(s)
}
func (r *Renderer) center(x, y, size int, c ink, s string) {
	r.text(x-font.MeasureString(r.faces[size], s).Round()/2, y, size, c, s)
}
func (r *Renderer) right(x, y, size int, c ink, s string) {
	r.text(x-font.MeasureString(r.faces[size], s).Round(), y, size, c, s)
}
func (r *Renderer) Draw(g *game.Game, help bool, effect game.Effect) {
	r.examinePanel = image.Rectangle{}
	if r.run != g {
		r.run, r.remembered = g, game.Marsh{}
	}
	r.world(g, effect)
	r.stats(g)
	r.log(g)
	if help {
		r.help()
	} else if g.Over() && effect.Kind == game.NoEffect {
		r.end(g)
	}
}

type tileStyle struct{ fg, bg ink }

var grass = tileStyle{0x607158, 0x141e19}
var styles = map[game.Tile]tileStyle{
	game.Grass:    grass,
	game.Sedge:    {0x637858, 0x151f19},
	game.Road:     {0x7c7157, 0x25241c},
	game.Water:    {0x3c747c, 0x10282e},
	game.Bridge:   {0xa08a66, 0x302b20},
	game.Reeds:    grass,
	game.Tree:     {0x508059, 0x16251b},
	game.Rock:     {0x758279, 0x1a2521},
	game.Wall:     {0xa1a89a, 0x2a3330},
	game.DryGrass: {0x97854b, 0x241f14},
	game.WoodWall: {0xad8a63, 0x35291e},
	game.Door:     {0xc69d69, 0x403221},
	game.Crate:    {0xa9895a, 0x332519},
	game.Ash:      {0x80756f, 0x241f20},
	'>':           {green, soft},
}

func (r *Renderer) cell(p image.Point, s string, size int, fg, bg ink) {
	// Map overlays (aim, cursor, actors) hide any shimmer under them.
	delete(r.water, p)
	delete(r.fires, p)
	r.drawCell(p, s, size, fg, bg)
}

func cellRect(p image.Point) image.Rectangle {
	return image.Rect(0, 0, cw, ch).Add(image.Pt(p.X*cw, p.Y*ch))
}

func cellCenter(p image.Point) image.Point {
	return image.Pt(p.X*cw+cw/2, p.Y*ch+ch/2)
}

func (r *Renderer) drawCell(p image.Point, s string, size int, fg, bg ink) {
	if r.ShowLoot || r.ShowCover {
		fg, bg = fg.gray(), bg.gray()
	}
	r.paintCell(p, s, size, fg, bg)
}

func (r *Renderer) paintCell(p image.Point, s string, size int, fg, bg ink) {
	if bg != 0 {
		r.fill(p.X*cw, p.Y*ch, cw, ch, bg)
	}
	center := cellCenter(p)
	r.center(center.X, center.Y, size, fg, s)
}

func (c ink) gray() ink {
	y := color.GrayModel.Convert(c.color()).(color.Gray).Y
	return ink(y) * 0x010101
}

func (c ink) blend(other ink, percent int) ink {
	a, b := c.color(), other.color()
	mix := func(low, high byte) ink {
		return ink((int(low)*(100-percent) + int(high)*percent) / 100)
	}
	return mix(a.R, b.R)<<16 | mix(a.G, b.G)<<8 | mix(a.B, b.B)
}

func terrainSize(t game.Tile) int {
	if t == game.Tree || t == game.Rock || t == game.Reeds {
		return 16
	}
	return 18
}

func (r *Renderer) world(g *game.Game, effect game.Effect) {
	clear(r.water)
	clear(r.fires)
	r.fill(0, 0, side, logY, bg)
	for y, row := range g.Map {
		for x, t := range row {
			p := image.Pt(x, y)
			light := g.Light[y][x]
			r.visible[y][x] = g.Visible(p)
			if d := g.Smoke[y][x]; d > 0 && g.SmokeVisible(p) {
				pattern := [...]string{"", "..'..", "::.oo", "o8o:o"}[d]
				k := (x*17 + y*7 + x*y + g.Turn) % len(pattern)
				r.drawCell(p, pattern[k:k+1], 16, white.scale(30+int(d)*11+3*k), ink(0x516260).scale(18+int(d)*20+k*3))
				continue
			}
			if !r.visible[y][x] {
				if seen := r.remembered[y][x]; seen != 0 {
					base := styles[seen]
					r.drawCell(p, string(seen), terrainSize(seen), base.fg.gray().scale(70), base.bg.gray().scale(70))
				}
				continue
			}
			// Remember the terrain before adding transient effects, loot or actors.
			r.remembered[y][x] = t
			if life := g.Flames[y][x]; life > 0 && light != game.FlashGlow {
				r.fires[p] = life
				r.drawFire(p, life)
				continue
			}
			s := string(t)
			base := styles[t]
			switch light {
			case game.FlashGlow:
				base = tileStyle{0x514122, 0xffe1a5}
			case game.Glow, game.Firelight:
				strength := int(g.LightStrength[y][x])
				tint := ink(0x183a2e)
				if light == game.Firelight {
					tint = 0x422921
				}
				base.fg = base.fg.scale(70 + 75*strength/100)
				base.bg = base.bg.scale(55).blend(tint, strength)
			default:
				if g.Head == game.NVGs {
					base.fg = ink(0x79bc85).scale(75 + int(base.fg.color().G)/4)
					base.bg = 0x112a1c
				} else if g.Head == game.Headlamp {
					base.fg = base.fg.scale(125)
					base.bg = base.bg.scale(125)
				}
			}
			base.fg = base.fg.scale(100 + (x*51+y*113+x*y*19)%9 - 4)
			if g.Corpses[y][x] != "" {
				s = "%"
				base.fg = 0xca7361
			}
			if t == game.Water && light != game.FlashGlow {
				r.water[p] = base
				r.drawWater(p, base)
				continue
			}
			r.drawCell(p, s, terrainSize(t), base.fg, base.bg)
		}
	}
	for p := range g.ChemLights {
		if g.Visible(p) {
			r.cell(p, "l", 20, bg, 0x99f5bf)
		}
	}
	for p, pile := range g.Ground {
		if g.Visible(p) && g.Corpses[p.Y][p.X] == "" && g.Flames[p.Y][p.X] == 0 {
			item := pile.List()[0]
			r.cell(p, item.Info().Glyph, 20, itemColor(item), 0x253331)
		}
	}
	if g.Throwing != game.None {
		r.throwPreview(g)
	}
	if g.Visible(g.Exit) {
		r.remembered[g.Exit.Y][g.Exit.X] = '>'
		r.cell(g.Exit, ">", 22, bg, green)
	}
	aim := g.Target != nil && g.Cursor == nil && effect.Kind == game.NoEffect
	if aim {
		path := game.Line(g.Player, g.Target.Pos)
		for _, p := range path[1 : len(path)-1] {
			if g.Visible(p) && p != g.Exit && g.Ground[p] == (game.Pack{}) {
				r.cell(p, ".", 20, gold, 0x463a20)
			}
		}
		r.brackets(g, g.Target.Pos, gold)
	}
	for _, e := range g.Enemies {
		if !g.Visible(e.Pos) {
			continue
		}
		s, fg, b := "r", ink(0xff9572), ink(0x532c22)
		if e.Bandit {
			s, fg, b = "B", red, 0x612623
		}
		if aim && e == g.Target {
			fg, b = bg, gold
		}
		if (effect.Kind == game.Shot || effect.Kind == game.Strike) && effect.From == e.Pos {
			fg, b = bg, red
		}
		r.cell(e.Pos, s, 20, fg, b)
	}
	if g.Flames[g.Player.Y][g.Player.X] > 0 {
		r.cell(g.Player, "@", 22, white, 0xa33c1b)
	} else {
		r.cell(g.Player, "@", 22, bg, gold)
	}
	if effect.Kind != game.Shot && effect.Delta < 0 && g.Visible(effect.To) {
		r.cell(effect.To, "*", 22, white, 0x9c3725)
	}
	if g.Cursor != nil {
		p := *g.Cursor
		s := string(g.Map.At(p))
		switch e := g.VisibleEnemy(p); {
		case p == g.Player:
			s = "@"
		case !g.Visible(p):
			s = "?"
			if seen := r.remembered.At(p); seen != 0 {
				s = string(seen)
			}
		case p == g.Exit:
			s = ">"
		case e != nil && e.Bandit:
			s = "B"
		case e != nil:
			s = "r"
		case g.ChemLights[p] > 0:
			s = "l"
		case g.Corpses[p.Y][p.X] != "":
			s = "%"
		case g.Visible(p) && g.Ground[p] != (game.Pack{}):
			s = g.Ground[p].List()[0].Info().Glyph
		}
		c := cyan
		if g.Throwing != game.None && g.ThrowProblem(p) != "" {
			c = red
		}
		r.brackets(g, p, c)
		r.cell(p, s, 20, bg, c)
	}
	if r.ShowLoot || r.ShowCover {
		r.highlights(g)
	}
}

func (r *Renderer) brackets(g *game.Game, center image.Point, c ink) {
	for i, s := range []string{"[", "]"} {
		p := center.Add(image.Pt(i*2-1, 0))
		if g.Map.At(p) != 0 && p != g.Player && (!g.Visible(p) || (p != g.Exit && g.VisibleEnemy(p) == nil && g.Ground[p] == (game.Pack{}))) {
			r.cell(p, s, 20, c, 0x16211f)
		}
	}
}

func (r *Renderer) heading(y int, title, value string, c ink) {
	r.fill(side, y, Width-side, 38, soft)
	r.text(left, y+18, 18, c, title)
	r.right(right, y+18, 16, white, value)
}

func (r *Renderer) stats(g *game.Game) {
	r.fill(side, 0, Width-side, Height, panel)
	breath := ""
	if g.HoldingBreath {
		breath = fmt.Sprintf("BREATH +%d%%", game.BreathBonus)
	}
	r.heading(0, fmt.Sprintf("@ LONER $%d", g.Pack[game.BanditBadge]), breath, gold)
	c := green
	if g.HP <= 50 {
		c = gold
	}
	if g.HP <= 25 {
		c = red
	}
	if g.Flames[g.Player.Y][g.Player.X] > 0 {
		r.text(left, 60, 16, red, "ON FIRE")
	} else {
		r.text(left, 60, 16, dim, "HEALTH")
	}
	r.right(right, 60, 18, c, fmt.Sprintf("%d / 100", g.HP))
	r.text(left, 82, 20, line, strings.Repeat("=", 20))
	r.text(left, 82, 20, c, strings.Repeat("=", (g.HP+4)/5))
	r.text(left, 111, 16, dim, "ARMOR")
	armor := g.Armor.Info().Name
	if g.Armor != game.None {
		armor += fmt.Sprintf(" -%d", g.Armor.Info().Protection)
	}
	r.right(right, 111, 16, white, armor)
	r.text(left, 144, 16, dim, "WEAPON")
	r.right(right, 144, 18, white, g.Weapon.Info().Name)
	ammoLabel := "AMMO"
	if len(g.Weapon.Info().Modes) > 1 {
		ammoLabel = strings.ToUpper(g.Mode().String())
	}
	r.text(left, 177, 16, dim, ammoLabel)
	c = white
	loaded := g.Loaded[g.Weapon]
	if g.Weapon == game.None {
		c = dim
	} else if loaded <= 2 {
		c = red
	}
	r.right(right, 177, 20, c, fmt.Sprintf("%02d / %02d", loaded, g.Pack[game.Rounds]))

	stance, center := "Standing", "S"
	if g.Crouched {
		stance, center = "Crouched", "C"
	}
	r.heading(202, "COVER", stance, gold)
	for y := -1; y <= 1; y++ {
		for x := -1; x <= 1; x++ {
			p := g.Player.Add(image.Pt(x, y))
			level := g.Map.At(p).Cover()
			s := []string{".", "+", "#"}[level]
			fg := []ink{red, gold, green}[level]
			b := []ink{0x402523, 0x43381f, 0x1e402d}[level]
			if !g.Visible(p) {
				s, fg, b = "?", dim, soft
			}
			if x == 0 && y == 0 {
				s, fg, b = center, bg, gold
			}
			cx, cy := left+61+x*42, 316+y*42
			r.fill(cx-19, cy-19, 38, 38, b)
			r.center(cx, cy, 20, fg, s)
		}
	}
	r.text(left+138, 274, 16, red, ". Open")
	r.text(left+138, 316, 16, gold, "+ Fragile")
	r.text(left+138, 358, 16, green, "# Solid")
	r.focus(g)
	r.heading(532, "MAP KEY", "", gold)
	for i, row := range [][3]string{
		{"B Bandit", "r Rat", "% Corpse"},
		{"~ Water", "= Bridge", ": Road"},
		{"T Tree", "O Rock", "# Wall"},
		{"| Wood", "D Door", "X Crate"},
		{"; Dry", "\" Reeds", "^ Fire"},
		{"+ Medical", "& Stew", "m Meat"},
		{"$ Badge", ". Ammo", "_ Ash"},
		{"→ Weapon", "[ Armor", ""},
		{"s Smoke", "* Blast", "> Exit"},
		{"h Lamp", "n NVGs", "l Chem"},
	} {
		for j, label := range row {
			r.text(left+j*85, 578+i*14, 14, white, label)
		}
	}
	device := "Sight"
	if g.Head != game.None {
		device = g.Head.Info().Name
	}
	r.heading(logY, "> EAST", fmt.Sprintf("%s %d", device, g.SightRange()), green)
	if corpse := g.CorpseHere(); corpse != "" {
		r.text(left, logY+58, 16, gold, "[G] Search "+corpse)
	} else if pile := g.Ground[g.Player]; pile != (game.Pack{}) {
		r.text(left, logY+58, 16, gold, "[G] "+pile.List()[0].Info().Name)
	} else {
		if g.Visible(g.Exit) {
			r.text(left, logY+58, 16, green, "Exit  "+distance(g.Player, g.Exit))
		} else {
			r.text(left, logY+58, 16, dim, "Find the eastern exit")
		}
	}
}

func distance(a, b image.Point) string {
	d := game.Distance(a, b)
	if d == 1 {
		return "1 tile"
	}
	return fmt.Sprintf("%d tiles", d)
}

var terrain = map[game.Tile]string{
	game.Grass: "Grass", game.Sedge: "Sedge", game.Road: "Road", game.Reeds: "Reeds",
	game.Water: "Deep water", game.Bridge: "Plank bridge", game.Tree: "Tree", game.Rock: "Boulder", game.Wall: "Wall", game.DryGrass: "Dry grass", game.WoodWall: "Wooden wall", game.Door: "Wooden door", game.Crate: "Wooden crate", game.Ash: "Charred ground",
}

func (r *Renderer) focus(g *game.Game) {
	if g.Cursor != nil {
		p := *g.Cursor
		if g.Throwing != game.None {
			i := g.Throwing
			r.heading(392, "THROW", fmt.Sprintf("%d / %d tiles", game.Distance(g.Player, p), i.Info().ThrowRange), gold)
			r.text(left, 454, 18, white, i.Info().Name)
			path := g.PreviewThrow(p)
			landing := path[len(path)-1]
			msg, c := "Keypad / Tab to aim", dim
			switch err, e := g.ThrowProblem(p), g.VisibleEnemy(p); {
			case err != "":
				msg, c = err, red
			case i == game.RDG5 && g.Visible(landing) && slices.Contains(g.Area(landing, game.BlastRadius), g.Player):
				msg, c = "Inside blast radius!", red
			case landing != p:
				msg, c = "Throw will fall short", gold
			case !g.Visible(p):
				msg, c = "Blind throw", gold
			case i == game.ChemLight:
				msg, c = fmt.Sprintf("Lights %d tiles, %d turns", game.ChemRadius, game.ChemDuration), green
			case i == game.RDG1:
				msg, c = "Drifts up to 3 tiles", cyan
			case e != nil:
				msg, c = e.Name()+" / "+e.Condition(), cyan
			}
			r.text(left, 480, 16, c, msg)
			r.text(left, 508, 16, gold, "[F] Throw  [Esc] Cancel")
			return
		}
		r.heading(392, "EXAMINE", distance(g.Player, p), cyan)
		if !g.Visible(p) {
			r.text(left, 456, 18, dim, "Out of sight")
			return
		}
		title, detail, below := examineSummary(g, p)
		r.text(left, 457, 20, white, title)
		r.text(left, 482, 16, cyan, detail)
		r.text(left, 511, 16, dim, below)
		return
	}
	if e := g.Target; e != nil && g.Visible(e.Pos) {
		r.heading(392, "TARGET", distance(g.Player, e.Pos), gold)
		r.text(left, 457, 20, white, e.Name())
		r.right(right, 457, 18, green, fmt.Sprintf("%d%% HIT", g.Chance(e)))
		r.text(left, 482, 18, gold, e.Condition())
		r.text(left, 511, 16, dim, terrain[g.Map.At(e.Pos)])
	} else {
		r.heading(392, "TARGET", "", gold)
		r.text(left, 458, 18, dim, "No target")
		r.text(left, 511, 16, white, "Sight range")
		r.right(right, 511, 16, dim, fmt.Sprintf("%d tiles", g.SightRange()))
		if g.Weapon != game.None {
			r.text(left, 482, 16, white, "Weapon range")
			r.right(right, 482, 16, dim, fmt.Sprintf("%d tiles", g.Weapon.Info().Range))
		} else {
			r.text(left, 482, 16, white, "Knife only")
		}
	}
}

func (r *Renderer) log(g *game.Game) {
	r.fill(0, logY, side, Height-logY, bg)
	start := max(0, len(g.Log)-3)
	for i, m := range g.Log[start:] {
		y := logY + 17 + i*23
		c := white
		if m.Delta < 0 {
			c = red
		} else if m.Delta > 0 {
			c = green
		}
		r.text(12, y, 14, dim, fmt.Sprintf("%04d", m.Turn))
		if m.Delta != 0 {
			r.text(65, y, 18, c, fmt.Sprintf("%+d", m.Delta))
			r.text(116, y, 16, white, m.Text)
		} else {
			r.text(65, y, 16, c, m.Text)
		}
	}
}

func (r *Renderer) help() {
	const x = 142
	r.fill(x, 48, 724, 624, bg)
	r.fill(x+4, 52, 716, 616, panel)
	r.text(x+28, 86, 22, gold, "CONTROLS")
	r.right(x+696, 86, 16, dim, "[?] or [Esc] Close")
	for i, row := range [][2]string{
		{"Keypad 1–9", "Move or knife. Hold to keep walking."},
		{"5 / . / Space", "Wait one turn"},
		{"Tab", "Select the next enemy in firing range"},
		{"F / R", "Fire / reload"},
		{"M", "Switch fire mode. Bursts add recoil."},
		{"Hold Alt", "Label visible loot and dim the map"},
		{"Hold Ctrl", "Highlight cover and gray out other tiles"},
		{"B", fmt.Sprintf("Hold breath for +%d%% on the next shot", game.BreathBonus)},
		{"C", "Toggle crouch for better aim and cover"},
		{"Esc", "Clear aim or leave examine mode"},
		{"X / X again", "Examine / show or hide details"},
		{"Keypad in examine", "Move the examine cursor. 5 returns to you."},
		{"Tab in examine", "Cycle visible foes, bodies and supplies"},
		{"G / I", "Search corpse or pick up / inventory"},
		{"G / Enter in loot", "Take the selected stack. Esc leaves."},
		{"Up / Down", "Browse items without spending a turn"},
		{"U / E / D in pack", "Use medicine / equip or eat / drop"},
		{"T / E / A on map", "Open the Throw / Equip / Use picker"},
		{"Enter in picker", "Confirm the selected item"},
		{"Keypad / Tab", "Aim even in darkness / cycle enemies"},
		{"F / Enter", "Throw (1 turn). Esc cancels for free."},
		{"Enter", "New run after escape or death"},
	} {
		y := 115 + i*21
		r.text(x+28, y, 16, gold, row[0])
		r.text(x+222, y, 16, white, row[1])
	}
	r.text(x+28, 613, 16, dim, "Moving ends crouch and held breath. Smoke blocks sight.")
	r.text(x+28, 638, 16, dim, "Reach the green > on the eastern edge to escape.")
}

func (r *Renderer) end(g *game.Game) {
	r.fill(244, 280, 520, 160, bg)
	r.fill(248, 284, 512, 152, panel)
	title, c := "EXTRACTION COMPLETE", green
	if g.HP <= 0 {
		title, c = "LONER DOWN", red
	}
	r.center(504, 321, 26, c, title)
	r.center(504, 363, 16, white, fmt.Sprintf("%d turns  /  %d badges", g.Turn-1, g.Pack[game.BanditBadge]))
	r.center(504, 402, 18, gold, "[ENTER] New run")
}

func (r *Renderer) throwPreview(g *game.Game) {
	p := *g.Cursor
	if g.ThrowProblem(p) != "" {
		return
	}
	path := g.PreviewThrow(p)
	for _, q := range path[1:] {
		if q != p && (!g.Visible(q) || g.Ground[q] == (game.Pack{})) {
			r.cell(q, ".", 20, gold, 0x463a20)
		}
	}
	p = path[len(path)-1]
	if g.Throwing != game.RDG5 || !g.Visible(p) {
		return
	}
	for _, q := range g.Area(p, game.BlastRadius) {
		if !g.Visible(q) {
			continue
		}
		s := string(g.Map.At(q))
		if g.Corpses[q.Y][q.X] != "" {
			s = "%"
		} else if pile := g.Ground[q]; pile != (game.Pack{}) && g.Visible(q) {
			s = pile.List()[0].Info().Glyph
		}
		r.cell(q, s, 16, red, 0x4b2420)
	}
}
