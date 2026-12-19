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
	water               map[image.Point]waterTile
	ripples             map[image.Point]int
	phase               int
	ShowLoot, ShowCover bool
	run                 *game.Game
	level               int
	remembered          game.Marsh
	visible             [game.Height][game.Width]bool
	examinePanel        image.Rectangle
	fires               map[image.Point]uint8
	alertFlashes        []alertFlash
}

func New() *Renderer {
	bounds := image.Rect(0, 0, Width, Height)
	r := &Renderer{RGBA: image.NewRGBA(bounds), faces: make(map[int]font.Face), overlay: image.NewRGBA(bounds), water: make(map[image.Point]waterTile), fires: make(map[image.Point]uint8)}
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

func (r *Renderer) fitText(size, width int, s string) string {
	if font.MeasureString(r.faces[size], s).Ceil() <= width {
		return s
	}
	glyphs := []rune(s)
	for len(glyphs) > 0 {
		glyphs = glyphs[:len(glyphs)-1]
		short := string(glyphs) + "…"
		if font.MeasureString(r.faces[size], short).Ceil() <= width {
			return short
		}
	}
	return ""
}
func (r *Renderer) Draw(g *game.Game, help bool, effect game.Effect) {
	r.examinePanel = image.Rectangle{}
	if r.run != g || r.level != g.Level() {
		r.run, r.level, r.remembered = g, g.Level(), game.Marsh{}
		r.alertFlashes = nil
	}
	r.world(g, effect)
	r.ripples = rippleArrivals(&g.Map, effect)
	r.stats(g)
	r.log(g)
	if help {
		r.help()
	} else if g.Over() && effect.Kind == game.NoEffect {
		r.end(g)
	}
}

type tileStyle struct{ fg, bg ink }

func terrainStyle(t game.Tile) tileStyle {
	if t == '>' {
		return tileStyle{green, soft}
	}
	info := t.Info()
	return tileStyle{ink(info.Color), ink(info.Background)}
}

func terrainGlyph(t game.Tile) string {
	if t == '>' {
		return ">"
	}
	return t.Info().Glyph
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
	if t.SmallGlyph() {
		return 16
	}
	return 18
}

func (r *Renderer) world(g *game.Game, effect game.Effect) {
	clear(r.water)
	clear(r.fires)
	r.fill(0, 0, side, logY, bg)
	blinded := g.NVGBlinded()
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
				if seen := r.remembered[y][x]; seen != 0 && !blinded {
					base := terrainStyle(seen)
					r.drawCell(p, terrainGlyph(seen), terrainSize(seen), base.fg.gray().scale(70), base.bg.gray().scale(70))
				}
				continue
			}
			// Remember the terrain before adding transient effects, loot or actors.
			if !blinded && (!g.SandboxMapRevealed() || g.InFieldOfView(p)) {
				r.remembered[y][x] = t
			}
			life := g.Flames[y][x]
			if t == game.Campfire {
				life = 3
			}
			if life > 0 && light != game.FlashGlow {
				r.fires[p] = life
				r.drawFire(p, life)
				continue
			}
			s := terrainGlyph(t)
			base := terrainStyle(t)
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
				if g.LampActive() {
					base.fg = base.fg.scale(125)
					base.bg = base.bg.scale(125)
				} else if g.Lighting() != game.Daylight && !g.NightVisionActive() {
					base.fg = base.fg.scale(64)
					base.bg = base.bg.scale(78)
				}
			}
			base.fg = base.fg.scale(100 + (x*51+y*113+x*y*19)%9 - 4)
			if g.Corpses[y][x] != "" {
				s = "%"
				base.fg = 0xca7361
			}
			if t.IsWater() && light != game.FlashGlow {
				r.water[p] = waterTile{base, s}
				r.drawWater(p, r.water[p])
				continue
			}
			blood := g.Blood[y][x]
			if blood > 0 && light != game.FlashGlow && !t.IsWater() {
				r.drawBlood(p, s, terrainSize(t), base, int(blood), g.Corpses[y][x] != "")
				continue
			}
			r.drawCell(p, s, terrainSize(t), base.fg, base.bg)
		}
	}
	if g.IsSandbox() {
		for i, label := range []string{"GEAR", "HEALING", "SUPPLIES", "TARGETS"} {
			p := image.Pt(3+i*15, 8)
			if i == 3 {
				p.X = 50
			}
			if r.visible[p.Y][p.X] {
				r.text(p.X*cw, p.Y*ch+ch/2, 14, dim, label)
			}
		}
	}
	for p := range g.ChemLights {
		if g.Visible(p) {
			r.cell(p, "l", 20, bg, 0x99f5bf)
		}
	}
	for p, pile := range g.Ground {
		if g.Visible(p) && g.Map.At(p) != game.Stash && g.Corpses[p.Y][p.X] == "" && g.Flames[p.Y][p.X] == 0 {
			item := pile.List()[0]
			r.cell(p, item.Info().Glyph, 20, itemColor(item), 0x253331)
		}
	}
	if g.Throwing != game.None {
		r.throwPreview(g)
	}
	if g.Visible(g.Exit) {
		if !blinded {
			r.remembered[g.Exit.Y][g.Exit.X] = '>'
		}
		r.cell(g.Exit, ">", 22, bg, green)
	}
	aim := g.Target != nil && g.Cursor == nil && effect.Kind == game.NoEffect && g.InFieldOfView(g.Target.Pos)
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
		info := e.Info()
		s, fg, b := info.Glyph, ink(info.Color), ink(info.Background)
		if aim && e == g.Target {
			fg, b = bg, gold
		}
		if (effect.Kind == game.Shot || effect.Kind == game.Strike) && effect.From == e.Pos {
			fg, b = bg, red
		}
		r.cell(e.Pos, s, 20, fg, b)
	}
	if g.HP <= 0 {
		r.cell(g.Player, "%", 18, 0xca7361, 0x421b20)
	} else if g.Flames[g.Player.Y][g.Player.X] > 0 {
		r.cell(g.Player, "@", 22, white, 0xa33c1b)
	} else {
		r.cell(g.Player, "@", 22, bg, gold)
	}
	if g.Cursor != nil {
		p := *g.Cursor
		s := terrainGlyph(g.Map.At(p))
		switch e := g.VisibleEnemy(p); {
		case p == g.Player:
			s = "@"
		case !g.Visible(p):
			s = "?"
			if seen := r.remembered.At(p); seen != 0 && !blinded {
				s = terrainGlyph(seen)
			}
		case p == g.Exit:
			s = ">"
		case e != nil:
			s = e.Info().Glyph
		case g.ChemLights[p].Expires > 0:
			s = "l"
		case g.Corpses[p.Y][p.X] != "":
			s = "%"
		case g.Visible(p) && g.Map.At(p) != game.Stash && g.Ground[p] != (game.Pack{}):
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
	r.text(left, y+18, 16, c, title)
	r.right(right, y+18, 16, white, value)
}

func (r *Renderer) stats(g *game.Game) {
	r.fill(side, 0, Width-side, Height, panel)
	sight, sightColor := fmt.Sprintf("Sight %g", g.SightRange()), green
	if g.NVGBlinded() {
		sight, sightColor = "BLINDED", red
	}
	r.heading(0, strings.ToUpper(g.Lighting().String()), sight, sightColor)
	objective, objectiveColor := "Find the eastern exit", dim
	switch {
	case g.IsSandbox():
		objective = "Test gear in Sandbox"
	case g.ExitLeadsToCamp():
		objective = "Find the bandit camp"
		if g.Visible(g.Exit) {
			objective, objectiveColor = "Camp entrance  "+distance(g.Player, g.Exit), green
		}
	case g.Visible(g.Exit):
		objective, objectiveColor = "Exit  "+distance(g.Player, g.Exit), green
	case g.Level() == 2:
		objective = "Bandit camp / Exit east"
	}
	r.text(left, 53, 16, objectiveColor, objective)

	breath := ""
	if g.HoldingBreath {
		breath = fmt.Sprintf("BREATH +%d%%", g.Weapon.Info().BreathAccuracyBonus)
	}
	r.heading(76, fmt.Sprintf("@ %s $%d", strings.ToUpper(g.FactionName()), g.Pack[game.BanditBadge]), breath, gold)
	healthColor := green
	if g.HP <= 50 {
		healthColor = gold
	}
	if g.HP <= 25 {
		healthColor = red
	}
	r.statusMeter(132, "HEALTH", g.HP, healthColor)
	r.statusMeter(156, "RADIATION", 0, cyan)
	r.text(left, 180, 16, dim, "ARMOR")
	r.right(right, 180, 16, white, r.fitText(16, right-left-70, g.Armor.Info().Name))
	r.text(left, 204, 16, dim, "WEAPON")
	r.right(right, 204, 16, white, r.fitText(16, right-left-80, g.Weapon.Info().Name))
	ammoLabel := "AMMO"
	if ammo := g.Weapon.Ammo().Info(); ammo.Caliber != "" {
		ammoLabel = ammo.Caliber
	}
	if len(g.Weapon.Info().Modes) > 1 {
		ammoLabel += " " + strings.ToUpper(strings.Fields(g.Mode().String())[0])
	}
	r.text(left, 228, 16, dim, r.fitText(16, right-left-85, ammoLabel))
	ammoColor := white
	loaded := g.Loaded[g.Weapon]
	if g.Weapon == game.None {
		ammoColor = dim
	} else if loaded <= 2 {
		ammoColor = red
	}
	r.right(right, 228, 16, ammoColor, fmt.Sprintf("%02d / %02d", loaded, g.Pack[g.Weapon.Ammo()]))

	stance, center := "Standing", "S"
	if g.Crouched {
		stance, center = "Crouched", "C"
	}
	if g.Flames[g.Player.Y][g.Player.X] > 0 {
		stance += " / On fire"
	}
	r.heading(250, "STATUS", stance, gold)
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
			cx, cy := (left+right)/2+x*32, 341+y*32
			r.fill(cx-14, cy-14, 28, 28, b)
			r.center(cx, cy, 16, fg, s)
		}
	}
	r.focus(g)
	r.target(g)
	if site := g.LootHere(); site != "" {
		r.text(left, logY+32, 16, gold, r.fitText(16, right-left, "[G] Search "+site))
	} else if pile := g.Ground[g.Player]; pile != (game.Pack{}) {
		r.text(left, logY+32, 16, gold, r.fitText(16, right-left, "[G] "+pile.List()[0].Info().Name))
	} else if g.IsSandbox() {
		r.text(left, logY+32, 16, dim, "[F3] FOV   [F2] Menu")
	}
}

func (r *Renderer) statusMeter(y int, label string, value int, c ink) {
	const barLeft, barRight = left + 102, right - 49
	r.text(left, y, 16, dim, label)
	r.fill(barLeft, y-3, barRight-barLeft, 7, line)
	r.fill(barLeft, y-3, (barRight-barLeft)*max(0, min(value, 100))/100, 7, c)
	r.right(right, y, 16, c, fmt.Sprintf("%d%%", value))
}

func distance(a, b image.Point) string {
	d := game.Distance(a, b)
	if d == 1 {
		return "1 tile"
	}
	return fmt.Sprintf("%d tiles", d)
}

func (r *Renderer) focus(g *game.Game) {
	if g.Cursor != nil {
		p := *g.Cursor
		if g.Throwing != game.None {
			i := g.Throwing
			r.heading(392, "THROW", fmt.Sprintf("%d / %d tiles", game.Distance(g.Player, p), i.Info().ThrowRange), gold)
			r.text(left, 454, 16, white, i.Info().Name)
			path := g.PreviewThrow(p)
			landing := path[len(path)-1]
			msg, c := "Keypad / Tab to aim", dim
			switch err, e := g.ThrowProblem(p), g.VisibleEnemy(p); {
			case err != "":
				msg, c = err, red
			case i.Info().Landing == "blast" && g.Visible(landing) && slices.Contains(g.Area(landing, i.Info().EffectRadius), g.Player):
				msg, c = "Inside blast radius!", red
			case landing != p:
				msg, c = "Throw will fall short", gold
			case !g.Visible(p):
				msg, c = "Blind throw", gold
			case i.Info().Landing == "light":
				msg, c = fmt.Sprintf("Lights %d tiles, %d turns", i.Info().EffectRadius, i.Info().EffectDuration), green
			case i.Info().Landing == "smoke":
				msg, c = fmt.Sprintf("Drifts up to %d tiles", i.Info().EffectRadius), cyan
			case e != nil:
				msg, c = e.Name()+" / "+e.Condition(), cyan
			}
			r.text(left, 480, 16, c, msg)
			r.text(left, 508, 16, gold, "[Enter] Throw  [Esc] Cancel")
			return
		}
		r.heading(392, "EXAMINE", distance(g.Player, p), cyan)
		if !g.Visible(p) {
			r.text(left, 456, 16, dim, "Out of sight")
			return
		}
		title, detail, below := examineSummary(g, p)
		r.text(left, 457, 16, white, title)
		r.text(left, 482, 16, cyan, detail)
		r.text(left, 511, 16, dim, below)
		return
	}
	r.text(left, 409, 16, dim, "OPTICS")
	r.right(right, 409, 16, white, g.Head.Info().Name)
	r.text(left, 439, 16, dim, "MELEE")
	r.right(right, 439, 16, white, g.MeleeWeapon().Info().Name)
	noise := "Quiet"
	if g.LastNoise > 0 {
		noise = fmt.Sprintf("Noise %d", g.LastNoise)
	}
	r.text(left, 469, 16, dim, noise)
	if g.Weapon != game.None {
		r.right(right, 469, 16, white, fmt.Sprintf("Range %d", g.Weapon.Info().Range))
	}
	r.text(left, 499, 16, dim, "TURN")
	r.right(right, 499, 16, white, fmt.Sprint(g.Turn))
}

func (r *Renderer) target(g *game.Game) {
	e := g.Target
	if e == nil || !g.InFieldOfView(e.Pos) {
		r.heading(532, "TARGET", "", gold)
		r.text(left, 593, 16, dim, "No target")
		return
	}
	r.heading(532, "TARGET", distance(g.Player, e.Pos), gold)
	r.text(left, 593, 16, white, e.Name())
	weapon := e.Weapon.Info().Name
	if e.Weapon == game.None {
		weapon = "Unarmed"
		if e.Info().PhysicalAttack != nil {
			weapon = "Natural attack"
		}
	}
	r.text(left, 626, 16, dim, "WEAPON")
	r.right(right, 626, 16, white, weapon)
	r.text(left, 658, 16, gold, e.Condition())
	r.right(right, 658, 16, green, fmt.Sprintf("%d%% HIT", g.Chance(e)))
	status, color := "Unaware", green
	if e.Alerted() {
		status, color = "Alerted", gold
	}
	r.text(left, 688, 16, color, status)
	outgoing := g.ShotCoverPenalty(g.Player, e.Pos, false)
	incoming := g.ShotCoverPenalty(e.Pos, g.Player, g.Crouched)
	r.text(left, 708, 16, dim, fmt.Sprintf("Cover  You %d / Foe %d", -incoming, -outgoing))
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
		{"Keypad 1–9", "Move or strike. Hold to keep walking."},
		{"5 / . / Space", "Wait one turn to build sight range"},
		{"Tab", "Select the next enemy in firing range"},
		{"F / R", "Fire / reload"},
		{"M", "Switch fire mode. Bursts add recoil."},
		{"Hold Alt", "Label visible loot and dim the map"},
		{"Hold Ctrl", "Highlight cover and gray out other tiles"},
		{"B", "Steady the next shot"},
		{"C", "Toggle crouch for quieter footsteps and better cover"},
		{"Esc", "Clear aim or leave examine mode"},
		{"X / X again", "Examine / show or hide details"},
		{"Keypad in examine", "Move the examine cursor. 5 returns to you."},
		{"Tab in examine", "Cycle visible foes, bodies and supplies"},
		{"G / I", "Search corpse or pick up / inventory"},
		{"Letter / Up / Down", "Select a stack to show its actions"},
		{"A / E / T / D", "Apply or eat / equip / aim throw / drop"},
		{"Esc / Tab in lists", "Back or close / next page"},
		{"T / E / A / D", "Open Throw / Equip / Apply / Drop"},
		{"Letter or Enter", "Confirm the item in a quick picker"},
		{"Keypad / Tab", "Aim even in darkness / cycle enemies"},
		{"Enter while aiming", "Throw (1 turn). Esc cancels for free."},
		{"Enter", "Start menu after escape or death"},
	} {
		y := 115 + i*21
		r.text(x+28, y, 16, gold, row[0])
		r.text(x+222, y, 16, white, row[1])
	}
	r.text(x+28, 613, 16, dim, "Crouching persists while moving. Moving ends held breath.")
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
	r.center(504, 363, 16, white, fmt.Sprintf("%d turns  /  %d bandit patches", g.Turn-1, g.Pack[game.BanditBadge]))
	r.center(504, 402, 18, gold, "[ENTER] Start menu")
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
	if g.Throwing.Info().Landing != "blast" || !g.Visible(p) {
		return
	}
	for _, q := range g.Area(p, g.Throwing.Info().EffectRadius) {
		if !g.Visible(q) {
			continue
		}
		s := terrainGlyph(g.Map.At(q))
		if g.Corpses[q.Y][q.X] != "" {
			s = "%"
		} else if pile := g.Ground[q]; pile != (game.Pack{}) && g.Visible(q) {
			s = pile.List()[0].Info().Glyph
		}
		r.cell(q, s, 16, red, 0x4b2420)
	}
}
