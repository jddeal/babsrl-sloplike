package main

import (
	"flag"
	"image"
	"image/draw"
	"log"
	"os"
	"slices"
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
	renderer       *ui.Renderer
	patch          []byte
	shimmer        image.Rectangle
	lastOverlay    image.Rectangle
	help, dirty    bool
	examineDetails bool
	turn           *game.Turn
	ticks          int
	pending        command
	inventory      ui.InventoryMode
	selected       int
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
		a.renderer.DrawStart(a.menuMode, a.chooseFaction, a.menuFaction)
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
		if a.inventory != ui.Closed && !a.help {
			a.renderer.DrawInventory(a.run, a.selected, a.inventory)
		} else if a.examineDetails && !a.help {
			a.renderer.DrawExamineDetails(a.run)
		}
		changed = a.renderer.Bounds()
	}
	var overlay *image.RGBA
	var bounds image.Rectangle
	if a.inventory == ui.Closed && !a.help {
		overlay, bounds = a.renderer.Overlay(effect, a.ticks, a.numbers)
	}
	// Restore the previous effect's pixels as well as painting the new ones.
	changed = changed.Union(a.lastOverlay).Union(bounds)
	a.lastOverlay = bounds
	a.dirty, a.animate, a.shimmer = false, false, image.Rectangle{}
	if changed.Empty() {
		return
	}
	nightVision := a.run.Head == game.NVGs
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
		}
	default:
		return
	}
	a.dirty = true
}

type command struct {
	key   ebiten.Key
	delta image.Point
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
			if a.inventory == ui.Closed {
				continue
			}
			d.Y--
		case ebiten.KeyArrowDown:
			if a.inventory == ui.Closed {
				continue
			}
			d.Y++
		case ebiten.KeyDigit5, ebiten.KeySpace, ebiten.KeyPeriod:
			key = ebiten.KeyDigit5
		case ebiten.KeyM, ebiten.KeyB, ebiten.KeyT, ebiten.KeyI, ebiten.KeyG, ebiten.KeyU, ebiten.KeyE, ebiten.KeyA, ebiten.KeyD, ebiten.KeyTab, ebiten.KeyX, ebiten.KeyF, ebiten.KeyR, ebiten.KeyC, ebiten.KeyEscape, ebiten.KeyEnter, ebiten.KeyNumpadEnter:
		default:
			if physical < ebiten.KeyNumpad1 || physical > ebiten.KeyNumpad9 {
				continue
			}
			i := int(key - ebiten.KeyDigit1)
			d = image.Pt(i%3-1, 1-i/3)
		}
		cmd := command{key, d}
		a.nextStep = 0
		if d != (image.Point{}) && a.inventory == ui.Closed && a.run.Cursor == nil {
			a.walking, a.heldKey, a.nextStep = cmd, physical, 21
		}
		return cmd
	}
	// Only walk when ready for another turn. Never buffer repeated steps
	// behind an animation, so releasing the key stops travel immediately.
	if a.nextStep > 0 {
		held := inpututil.KeyPressDuration(a.heldKey)
		switch {
		case held == 0 || a.inventory != ui.Closed || a.run.Cursor != nil || a.run.Over():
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
	if a.turn.Effect.Kind == game.NoEffect && !a.turn.Advance() {
		a.turn = nil
		return
	}
	e := a.turn.Effect
	a.ticks = ui.Duration(e)
	if e.Kind != game.Shot {
		a.numbers.Add(e.To, e.Delta)
		for _, hit := range e.Hits {
			a.numbers.Add(hit.At, hit.Delta)
		}
	}
}

func (a *app) manage(cmd command) {
	g := a.run
	list := a.inventory.List(g)
	enter := cmd.key == ebiten.KeyEnter || cmd.key == ebiten.KeyNumpadEnter
	switch {
	case cmd.key == ebiten.KeyI || cmd.key == ebiten.KeyEscape:
		a.inventory = ui.Closed
	case len(list) > 0 && cmd.delta.Y != 0:
		a.selected = (a.selected + cmd.delta.Y + len(list)) % len(list)
	case a.inventory == ui.ThrowPicker:
		if enter && len(list) > 0 {
			g.StartThrow(list[a.selected])
			a.inventory = ui.Closed
		}
	case a.inventory == ui.EquipPicker:
		if enter && len(list) > 0 {
			g.ToggleEquip(list[a.selected])
			a.inventory = ui.Closed
		}
	case a.inventory == ui.UsePicker:
		if enter && len(list) > 0 {
			a.useItem(list[a.selected])
		}
	case a.inventory == ui.Loot:
		if len(list) > 0 && (cmd.key == ebiten.KeyG || enter) {
			g.TakeLoot(list[a.selected])
			a.selected = max(0, min(a.selected, len(g.Ground[g.Player].List())-1))
		}
	case cmd.key == ebiten.KeyG && g.CorpseHere() != "":
		a.inventory, a.selected = ui.Loot, 0
	case cmd.key == ebiten.KeyG:
		g.Pickup()
		if len(list) > 0 {
			a.selected = slices.Index(g.Pack.List(), list[a.selected])
		}
	case len(list) == 0:
		return
	case cmd.key == ebiten.KeyT:
		g.StartThrow(list[a.selected])
		a.inventory = ui.Closed
	case cmd.key == ebiten.KeyE && list[a.selected].IsGear():
		g.ToggleEquip(list[a.selected])
	case cmd.key == ebiten.KeyD:
		g.Drop(list[a.selected])
		a.selected = max(0, min(a.selected, len(g.Pack.List())-1))
	default:
		item := list[a.selected]
		if (item.Food() && cmd.key == ebiten.KeyE) || (!item.Food() && cmd.key == ebiten.KeyU) {
			a.useItem(item)
		}
	}
}

func (a *app) useItem(item game.Item) {
	if healed := a.run.Consume(item); healed > 0 {
		a.inventory = ui.Closed
		a.numbers.Add(a.run.Player, healed)
	}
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
	if inpututil.IsKeyJustPressed(ebiten.KeySlash) || inpututil.IsKeyJustPressed(ebiten.KeyH) || (a.help && inpututil.IsKeyJustPressed(ebiten.KeyEscape)) {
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
		a.animate = a.animate || a.inventory == ui.Closed
	}
	cmd := a.readCommand()
	if a.turn != nil {
		// Hold one early keypress until the whole exchange finishes.
		if a.pending == (command{}) {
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
	if cmd == (command{}) {
		return nil
	}
	a.dirty = true
	g := a.run
	switch {
	case g.Over():
		if cmd.key == ebiten.KeyEnter || cmd.key == ebiten.KeyNumpadEnter {
			a.startMenu()
		}
	case a.inventory != ui.Closed:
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
		a.inventory, a.selected = ui.Carry, 0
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
		a.inventory, a.selected = ui.ThrowPicker, 0
	case cmd.key == ebiten.KeyE:
		a.inventory, a.selected = ui.EquipPicker, 0
	case cmd.key == ebiten.KeyA:
		a.inventory, a.selected = ui.UsePicker, 0
	case cmd.key == ebiten.KeyM:
		g.CycleMode()
	case cmd.key == ebiten.KeyG:
		if g.CorpseHere() != "" {
			a.inventory, a.selected = ui.Loot, 0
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
