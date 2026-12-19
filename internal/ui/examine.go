package ui

import (
	"fmt"
	"image"

	"stalkerl/internal/game"
)

func (r *Renderer) DrawExamineDetails(g *game.Game) {
	if g.Cursor == nil || g.Throwing != game.None || g.Over() {
		return
	}
	p := *g.Cursor
	offset := 0
	if p.X < game.Width/2 {
		offset = bagRight - mid
	}
	box := image.Rect(bagX+offset, bagY, mid+offset, bagBottom)
	r.examinePanel = box
	r.hideShimmer(box)
	r.fill(box.Min.X, box.Min.Y, box.Dx(), box.Dy(), bg)
	r.fill(box.Min.X+3, box.Min.Y+3, box.Dx()-6, box.Dy()-6, line)
	r.fill(box.Min.X+4, box.Min.Y+4, box.Dx()-8, box.Dy()-8, panel)
	r.fill(box.Min.X+4, box.Min.Y+4, box.Dx()-8, 46, soft)
	x := bagLeft + offset
	r.text(x, 67, 20, white, "EXAMINE DETAILS")
	r.text(x, 646, 16, dim, "[X] Hide details   [Esc] Exit examine")
	if !g.Visible(p) {
		r.text(x, 145, 20, dim, "Out of sight")
		return
	}

	pile := g.Ground[p]
	items := pile.List()
	if len(items) > 0 && g.VisibleEnemy(p) == nil {
		item := items[0]
		if equipped := r.drawItemCard(g, item, pile[item], g.GroundLoadedAt(p, item), offset); equipped != game.None {
			r.right(bagValue+offset, 563, 16, dim, "vs "+equipped.Info().Name)
		}
		r.text(x, 563, 16, white, fmt.Sprintf("On this tile  x%d", pile[item]))
		if len(items) > 1 {
			r.text(x, 594, 16, dim, fmt.Sprintf("Other item types  %d", len(items)-1))
		}
		return
	}
	if enemy := g.VisibleEnemy(p); enemy != nil {
		info := enemy.Info()
		r.drawPortrait(info.Appearance, offset)
		r.text(x, 294, 22, white, info.Name)
		r.drawDescription(x, 326, info.Description)
		r.text(x, 395, 16, cyan, enemy.Condition())
		r.text(x, 420, 16, dim, enemy.FactionName())
		return
	}
	title, detail, below := examineSummary(g, p)
	r.text(x, 145, 22, white, title)
	r.text(x, 177, 16, cyan, detail)
	r.text(x, 201, 16, dim, below)
}

func examineSummary(g *game.Game, p image.Point) (string, string, string) {
	t := g.Map.At(p)
	info := t.Info()
	title, detail := info.Name, info.Description
	if detail == "" {
		detail = []string{"Open", "Breakable cover", "Unbreakable cover"}[t.Cover()]
	}
	var below string
	if corpse := g.Corpses[p.Y][p.X]; corpse != "" {
		title, detail = corpse+" corpse", "Empty"
		if n := len(g.Ground[p].List()); n > 0 {
			detail = fmt.Sprintf("Loot stacks  %d", n)
		}
		below = title
	}
	if pile := g.Ground[p]; pile != (game.Pack{}) && g.Corpses[p.Y][p.X] == "" {
		title = pile.List()[0].Info().Name
		detail = info.Name
		if len(pile.List()) > 1 {
			detail = fmt.Sprintf("%d types of supplies", len(pile.List()))
		}
		below = title
	}
	if t == game.Stash && g.Corpses[p.Y][p.X] == "" {
		title, detail = info.Name, fmt.Sprintf("Loot stacks  %d", len(g.Ground[p].List()))
	}
	if e := g.VisibleEnemy(p); e != nil {
		title, detail = e.Name(), e.Condition()
		if below == "" {
			below = info.Name
		}
	} else if p == g.Player {
		title, detail = g.FactionName()+" (you)", info.Name
	} else if p == g.Exit {
		title, detail = "Eastern exit", "Extract from the area"
		if g.ExitLeadsToCamp() {
			title, detail = "Camp entrance", "Enter the bandit camp"
		}
	} else {
		below = ""
	}
	if expiry := g.ChemLights[p].Expires; expiry > 0 {
		below = fmt.Sprintf("Light  %d turns", expiry-g.Turn)
	}
	if g.Flames[p.Y][p.X] > 0 {
		below = fmt.Sprintf("Fire  -%d HP per turn", game.FireDamage)
	}
	return title, detail, below
}
