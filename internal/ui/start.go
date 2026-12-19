package ui

import (
	"fmt"

	"stalkerl/internal/game"
)

func (r *Renderer) DrawStart(mode int, chooseFaction bool, selected int, lighting game.Lighting) {
	r.fill(0, 0, Width, Height, bg)
	const x, y, w, h = 300, 148, 680, 500
	r.fill(x, y, w, h, line)
	r.fill(x+2, y+2, w-4, h-4, panel)
	r.text(x+36, y+52, 26, gold, "STALKERL")
	r.text(x+36, y+86, 16, dim, "BLACKWATER SWAMP")
	r.fill(x+36, y+116, w-72, 1, line)

	if !chooseFaction {
		r.menuRow(x+36, y+166, w-72, mode == 0, "New run", "Cross the swamp and extract through the bandit camp.")
		r.menuRow(x+36, y+240, w-72, mode == 1, "Sandbox", "Try every item against stationary, respawning enemies.")
		r.text(x+36, y+345, 18, white, "Starting light")
		r.right(x+w-36, y+345, 18, gold, "[Left / Right] "+lighting.String())
	} else {
		r.text(x+36, y+146, 18, white, "Choose your faction")
		for i, faction := range game.PlayableFactions() {
			_, weapon, armor := faction.Loadout()
			loadout := fmt.Sprintf("%s / %s", weapon.Info().Name, armor.Info().Name)
			r.menuRow(x+36, y+170+i*66, w-72, i == selected, faction.Name(), loadout)
		}
		pack, weapon, _ := game.PlayableFactions()[selected].Loadout()
		r.text(x+36, y+385, 16, dim, fmt.Sprintf("%d reserve rounds  /  %d item types", pack[weapon.Ammo()], len(pack.List())))
		r.right(x+w-36, y+h-36, 16, dim, "[Esc] Back")
	}
	r.text(x+36, y+h-36, 16, gold, "[Up / Down] Select   [Enter] Confirm")
}

func (r *Renderer) menuRow(x, y, width int, selected bool, title, description string) {
	background, heading, detail := bg, white, dim
	if selected {
		background, heading, detail = gold, bg, bg
	}
	r.fill(x, y, width, 58, background)
	r.text(x+18, y+18, 20, heading, title)
	r.text(x+18, y+40, 16, detail, description)
}

// TintNightVision maps the finished frame to green phosphor. Applying it after
// compositing keeps the HUD, inventory, and animated effects in the same palette.
func TintNightVision(pixels []byte) {
	for i := 0; i < len(pixels); i += 4 {
		luma := (77*int(pixels[i]) + 150*int(pixels[i+1]) + 29*int(pixels[i+2]) + 128) >> 8
		pixels[i], pixels[i+1], pixels[i+2] = byte(luma*3/8), byte(luma), byte(luma*5/8)
	}
}
