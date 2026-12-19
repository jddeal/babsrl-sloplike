package game

// The mode value is the maximum ammunition spent per trigger pull.
type FireMode int

const (
	Single FireMode = 1
	Burst  FireMode = 3
	Auto   FireMode = 5
)

func (m FireMode) String() string {
	switch m {
	case Burst:
		return "Burst x3"
	case Auto:
		return "Auto x5"
	default:
		return "Single"
	}
}

func (g *Game) Mode() FireMode {
	modes := g.Weapon.Info().Modes
	if len(modes) == 0 {
		return Single
	}
	return modes[g.modeIndex[g.Weapon]]
}

func (g *Game) CycleMode() {
	modes := g.Weapon.Info().Modes
	if len(modes) < 2 {
		return
	}
	g.modeIndex[g.Weapon] = (g.modeIndex[g.Weapon] + 1) % len(modes)
	g.log("%s. %s.", g.Weapon.Info().Name, g.Mode())
}

// Resolve each round against the world left by the previous impact. A
// fallen target leaves the rest of the salvo travelling along the same ray.
func (t *Turn) shoot() {
	g, e := t.g, t.aim
	g.Loaded[g.Weapon]--
	shot := Effect{Kind: Shot, From: g.Player, To: e.Pos, Item: g.Weapon, Muzzle: g.muzzleFlash(g.Player)}
	w := g.Weapon.Info()
	hit := g.rng.Intn(100) < max(5, g.Chance(e)-w.Recoil*t.fired)
	g.HoldingBreath = false
	damage := w.MinDamage + g.rng.Intn(w.MaxDamage-w.MinDamage+1)
	if e.HP > 0 && hit {
		shot.Delta = -min(e.HP, damage)
	} else {
		shot = g.missedRound(shot, damage)
	}
	t.fired++
	t.remaining--
	t.Effect = shot
}
