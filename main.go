package main

import (
	"flag"
	"image"
	"image/draw"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"stalkerl/internal/game"
	"stalkerl/internal/ui"
)

type app struct {
	run            *game.Game
	menuMode       int
	menuFaction    int
	chooseFaction  bool
	menuLighting   game.Lighting
	renderer       *ui.Renderer
	patch          []byte
	shimmer        image.Rectangle
	lastOverlay    image.Rectangle
	help, dirty    bool
	examineDetails bool
	turn           *game.Turn
	ticks          int
	pending        command
	inventory      ui.Inventory
	numbers        ui.Numbers
	animate        bool
	waterTicks     int
	walking        command
	heldKey        ebiten.Key
	nextStep       int
}

func (a *app) Layout(_, _ int) (int, int) { return ui.Width, ui.Height }

func (a *app) Draw(screen *ebiten.Image) {
	if !a.dirty && !a.animate && a.shimmer.Empty() {
		return
	}
	if a.run == nil {
		a.renderer.DrawStart(a.menuMode, a.chooseFaction, a.menuFaction, a.menuLighting)
		screen.WritePixels(a.renderer.Pix)
		a.dirty = false
		return
	}
	var effect game.Effect
	if a.turn != nil {
		effect = a.turn.Effect
	}
	changed := a.shimmer
	if a.dirty {
		a.renderer.Draw(a.run, a.help, effect)
		if a.inventory.Mode != ui.Closed && !a.help {
			a.renderer.DrawInventory(a.run, a.inventory)
		} else if a.examineDetails && !a.help {
			a.renderer.DrawExamineDetails(a.run)
		}
		changed = a.renderer.Bounds()
	}
	var overlay *image.RGBA
	var bounds image.Rectangle
	if a.inventory.Mode == ui.Closed && !a.help {
		overlay, bounds = a.renderer.Overlay(effect, a.ticks, a.numbers)
	}
	// Restore the previous effect's pixels as well as painting the new ones.
	changed = changed.Union(a.lastOverlay).Union(bounds)
	a.lastOverlay = bounds
	a.dirty, a.animate, a.shimmer = false, false, image.Rectangle{}
	if changed.Empty() {
		return
	}
	nightVision := a.run.NightVisionActive()
	if changed == a.renderer.Bounds() && bounds.Empty() && !nightVision {
		screen.WritePixels(a.renderer.Pix)
		return
	}
	size := changed.Dx() * changed.Dy() * 4
	if cap(a.patch) < size {
		a.patch = make([]byte, size)
	}
	patch := image.RGBA{Pix: a.patch[:size], Stride: changed.Dx() * 4, Rect: changed}
	draw.Draw(&patch, changed, a.renderer.RGBA, changed.Min, draw.Src)
	if !bounds.Empty() {
		draw.Draw(&patch, bounds, overlay, bounds.Min, draw.Over)
	}
	if nightVision {
		ui.TintNightVision(patch.Pix)
	}
	screen.SubImage(changed).(*ebiten.Image).WritePixels(patch.Pix)
}

func (a *app) startMenu() {
	*a = app{renderer: a.renderer, dirty: true}
}

func (a *app) updateStartMenu() {
	factions := game.PlayableFactions()
	selection, count := &a.menuMode, 2
	if a.chooseFaction {
		selection, count = &a.menuFaction, len(factions)
	}
	pressed := inpututil.IsKeyJustPressed
	switch {
	case pressed(ebiten.KeyArrowUp) || pressed(ebiten.KeyNumpad8):
		*selection = (*selection + count - 1) % count
	case pressed(ebiten.KeyArrowDown) || pressed(ebiten.KeyNumpad2):
		*selection = (*selection + 1) % count
	case pressed(ebiten.KeyEscape) && a.chooseFaction:
		a.chooseFaction = false
	case !a.chooseFaction && (pressed(ebiten.KeyArrowLeft) || pressed(ebiten.KeyArrowRight)):
		if a.menuLighting == game.Daylight {
			a.menuLighting = game.Night
		} else {
			a.menuLighting = game.Daylight
		}
	case pressed(ebiten.KeyEnter) || pressed(ebiten.KeyNumpadEnter):
		if !a.chooseFaction {
			a.chooseFaction, a.menuFaction = true, 0
		} else {
			seed := time.Now().UnixNano()
			faction := factions[a.menuFaction]
			if a.menuMode == 0 {
				a.run = game.NewRun(seed, faction)
			} else {
				a.run = game.NewSandbox(seed, faction)
			}
			a.run.SetLighting(a.menuLighting)
		}
	default:
		return
	}
	a.dirty = true
}

type command struct {
	key     ebiten.Key
	delta   image.Point
	pressed bool
}

func (a *app) readCommand() command {
	for _, key := range inpututil.AppendJustPressedKeys(nil) {
		physical := key
		var d image.Point
		if key >= ebiten.KeyNumpad1 && key <= ebiten.KeyNumpad9 {
			key = ebiten.KeyDigit1 + (key - ebiten.KeyNumpad1)
		}
		switch key {
		case ebiten.KeyArrowUp:
			if a.inventory.Mode == ui.Closed {
				continue
			}
			d.Y--
		case ebiten.KeyArrowDown:
			if a.inventory.Mode == ui.Closed {
				continue
			}
			d.Y++
		case ebiten.KeyDigit5, ebiten.KeySpace, ebiten.KeyPeriod:
			key = ebiten.KeyDigit5
		case ebiten.KeyM, ebiten.KeyB, ebiten.KeyT, ebiten.KeyI, ebiten.KeyG, ebiten.KeyU, ebiten.KeyE, ebiten.KeyA, ebiten.KeyD, ebiten.KeyTab, ebiten.KeyX, ebiten.KeyF, ebiten.KeyR, ebiten.KeyC, ebiten.KeyEscape, ebiten.KeyEnter, ebiten.KeyNumpadEnter:
		default:
			switch {
			case physical >= ebiten.KeyNumpad1 && physical <= ebiten.KeyNumpad9:
				i := int(key - ebiten.KeyDigit1)
				d = image.Pt(i%3-1, 1-i/3)
			case a.inventory.Mode != ui.Closed && key >= ebiten.KeyA && key <= ebiten.KeyZ:
			default:
				continue
			}
		}
		cmd := command{key: key, delta: d, pressed: true}
		a.nextStep = 0
		if d != (image.Point{}) && a.inventory.Mode == ui.Closed && a.run.Cursor == nil {
			a.walking, a.heldKey, a.nextStep = cmd, physical, 21
		}
		return cmd
	}
	// Only walk when ready for another turn. Never buffer repeated steps
	// behind an animation, so releasing the key stops travel immediately.
	if a.nextStep > 0 {
		held := inpututil.KeyPressDuration(a.heldKey)
		switch {
		case held == 0 || a.inventory.Mode != ui.Closed || a.run.Cursor != nil || a.run.Over():
			a.nextStep = 0
		case held >= a.nextStep && a.turn == nil:
			a.nextStep = held + 6
			return a.walking
		}
	}
	return command{}
}

// The simulation advances once per visible action, independently of drawing.
func (a *app) play() {
	if a.turn == nil {
		return
	}
	if a.turn.Effect.Kind == game.NoEffect {
		level := a.run.Level()
		if !a.turn.Advance() {
			if level != a.run.Level() {
				a.numbers = nil
				a.nextStep = 0
			}
			a.turn = nil
			return
		}
	}
	e := a.turn.Effect
	a.ticks = ui.Duration(e)
	a.renderer.FlashAlerts(e.Alerts)
	if e.Kind != game.Shot {
		a.numbers.AddHit(a.run, e.To, e.Delta)
		for _, hit := range e.Hits {
			a.numbers.AddHit(a.run, hit.At, hit.Delta)
		}
	}
}

func (a *app) manage(cmd command) {
	key := cmd.key.String()
	switch {
	case cmd.delta.Y < 0:
		key = "ArrowUp"
	case cmd.delta.Y > 0:
		key = "ArrowDown"
	case cmd.key == ebiten.KeyNumpadEnter:
		key = "Enter"
	case cmd.key == ebiten.KeyTab && ebiten.IsKeyPressed(ebiten.KeyShift):
		key = "Shift+Tab"
	}
	a.numbers.Add(a.run.Player, a.inventory.Handle(a.run, key))
}

func (a *app) Update() error {
	if a.run == nil {
		a.updateStartMenu()
		return nil
	}
	if a.run.IsSandbox() && inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		a.startMenu()
		return nil
	}
	if a.run.IsSandbox() && inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		a.run.ToggleSandboxFOV()
		a.dirty = true
		return nil
	}
	if a.run.IsSandbox() && inpututil.IsKeyJustPressed(ebiten.KeyF4) {
		a.run.SetLighting((a.run.Lighting() + 1) % (game.Underground + 1))
		a.dirty = true
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySlash) ||
		((a.help || a.inventory.Mode == ui.Closed) && inpututil.IsKeyJustPressed(ebiten.KeyH)) ||
		(a.help && inpututil.IsKeyJustPressed(ebiten.KeyEscape)) {
		a.nextStep = 0
		a.help = !a.help
		a.dirty = true
		a.pending = command{}
		return nil
	}
	if a.help {
		return nil
	}
	loot, cover := ebiten.IsKeyPressed(ebiten.KeyAlt), ebiten.IsKeyPressed(ebiten.KeyControl)
	if loot != a.renderer.ShowLoot || cover != a.renderer.ShowCover {
		a.renderer.ShowLoot, a.renderer.ShowCover = loot, cover
		a.dirty = true
	}
	if !a.run.Over() {
		a.waterTicks++
		if a.waterTicks == 8 {
			a.waterTicks = 0
			a.shimmer = a.shimmer.Union(a.renderer.Shimmer())
		}
	}
	if len(a.numbers) > 0 {
		a.numbers.Tick()
		a.animate = a.animate || a.inventory.Mode == ui.Closed
	}
	if a.renderer.TickAlerts() {
		a.animate = true
	}
	cmd := a.readCommand()
	if a.turn != nil {
		// Hold one early keypress until the whole exchange finishes.
		if !a.pending.pressed {
			a.pending = cmd
		}
		a.ticks--
		if ui.Animated(a.turn.Effect) {
			a.animate = true
		}
		if a.ticks > 0 {
			return nil
		}
		a.dirty = true
		if a.turn.Advance() {
			a.play()
			return nil
		}
		a.turn = nil
		cmd, a.pending = a.pending, command{}
	}
	if !cmd.pressed {
		return nil
	}
	a.dirty = true
	g := a.run
	switch {
	case g.Over():
		if cmd.key == ebiten.KeyEnter || cmd.key == ebiten.KeyNumpadEnter {
			a.startMenu()
		}
	case a.inventory.Mode != ui.Closed:
		a.manage(cmd)
	case g.Throwing != game.None:
		switch cmd.key {
		case ebiten.KeyEscape:
			g.CancelThrow()
		case ebiten.KeyTab:
			g.Cycle()
		case ebiten.KeyF, ebiten.KeyEnter, ebiten.KeyNumpadEnter:
			a.turn = g.Begin(game.Throw, game.Point{})
			a.play()
		default:
			if cmd.delta != (image.Point{}) || cmd.key == ebiten.KeyDigit5 {
				g.Look(cmd.delta)
			}
		}
	case cmd.key == ebiten.KeyI:
		a.inventory = ui.OpenInventory(ui.Carry)
	case cmd.key == ebiten.KeyX:
		if g.Cursor == nil {
			g.ToggleExamine()
		} else {
			a.examineDetails = !a.examineDetails
		}
	case cmd.key == ebiten.KeyTab:
		g.Cycle()
	case g.Cursor != nil:
		switch {
		case cmd.key == ebiten.KeyEscape:
			g.ToggleExamine()
			a.examineDetails = false
		case cmd.delta != (image.Point{}) || cmd.key == ebiten.KeyDigit5:
			g.Look(cmd.delta)
		}
	case cmd.key == ebiten.KeyT:
		a.inventory = ui.OpenInventory(ui.ThrowPicker)
	case cmd.key == ebiten.KeyE:
		a.inventory = ui.OpenInventory(ui.EquipPicker)
	case cmd.key == ebiten.KeyA:
		a.inventory = ui.OpenInventory(ui.UsePicker)
	case cmd.key == ebiten.KeyD:
		a.inventory = ui.OpenInventory(ui.DropPicker)
	case cmd.key == ebiten.KeyM:
		g.CycleMode()
	case cmd.key == ebiten.KeyG:
		if g.LootHere() != "" {
			a.inventory = ui.OpenInventory(ui.Loot)
		} else {
			g.Pickup()
		}
	case cmd.key == ebiten.KeyEscape:
		g.Target = nil
	default:
		action := game.Move
		switch cmd.key {
		case ebiten.KeyB:
			action = game.HoldBreath
		case ebiten.KeyF:
			action = game.Fire
		case ebiten.KeyC:
			action = game.Stance
		case ebiten.KeyR:
			action = game.Reload
		case ebiten.KeyDigit5:
			action = game.Wait
		default:
			if cmd.delta == (image.Point{}) {
				return nil
			}
		}
		a.turn = g.Begin(action, cmd.delta)
		if a.turn == nil {
			a.nextStep = 0
		}
		a.play()
	}
	return nil
}

func main() {
	contentDir := flag.String("content", "", "load editable content from this directory")
	flag.Parse()
	if *contentDir != "" {
		if err := game.LoadContent(os.DirFS(*contentDir)); err != nil {
			log.Fatal(err)
		}
	} else if err := game.EmbeddedContentError(); err != nil {
		log.Fatal(err)
	}
	// The logical screen retains pixels between Draw calls. Visual changes
	// come from Update at 60 ticks per second, including on faster displays.
	ebiten.SetTPS(60)
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetWindowSize(ui.Width, ui.Height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("STALKERL // Blackwater Swamp")
	a := &app{
		renderer: ui.New(),
		dirty:    true,
	}
	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
}
