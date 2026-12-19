package game

import (
	"slices"
	"testing"
)

func TestCrouchedStepsPreserveStealth(t *testing.T) {
	for _, crouched := range []bool{false, true} {
		g := arena()
		g.Crouched = crouched
		e := g.Enemies[0]
		g.Enemies = []*Enemy{e}
		e.Pos = pt(14, 10)
		turn := g.Begin(Move, pt(1, 0))
		wantNoise := 4
		if crouched {
			wantNoise = 1
		}
		if turn == nil || g.LastNoise != wantNoise || e.Alerted() == crouched ||
			slices.Contains(turn.Effect.Alerts, e) == crouched {
			t.Fatalf("unexpected footstep alert or noise with crouch %t", crouched)
		}
		for turn.Advance() {
		}
		if g.Crouched != crouched || e.Alerted() == crouched {
			t.Fatalf("enemy spotted the sneak or lost the noisy player with crouch %t", crouched)
		}
	}
}

func TestGunfireAlertsBeforeImpact(t *testing.T) {
	g := arena()
	g.Crouched = true
	target, hidden := g.Enemies[0], g.Enemies[1]
	target.Pos, hidden.Pos = pt(10, 6), pt(17, 10)
	g.Map[10][12] = Wall
	far := &Enemy{Pos: pt(30, 10), HP: 16}
	g.Enemies = append(g.Enemies, far)
	g.Target = target
	hp := target.HP
	turn := g.Begin(Fire, Point{})
	if turn == nil || turn.Effect.Kind != Shot || target.HP != hp || g.LastNoise != gunshotNoise {
		t.Fatal("gunfire should make noise before applying damage")
	}
	if !target.Alerted() || !hidden.Alerted() || hidden.lastKnown != g.Player || far.Alerted() {
		t.Fatal("gunfire should immediately reveal the player to enemies within earshot")
	}
	if !slices.Equal(turn.Effect.Alerts, []*Enemy{target}) {
		t.Fatal("only visible enemies should produce alert feedback")
	}
	turn.Advance()
	if len(turn.Effect.Alerts) != 0 {
		t.Fatal("impact replayed the firing alert")
	}
}

func TestEnemyInvestigatesNoiseThenLosesTrail(t *testing.T) {
	g := arena()
	e := g.Enemies[0]
	e.Pos = pt(25, 10)
	g.Enemies = []*Enemy{e}
	sound := pt(25, 14)
	g.makeNoise(&Effect{}, sound, blastNoise)
	g.Act(Wait, Point{})
	if e.Pos != pt(25, 11) || !e.Alerted() {
		t.Fatal("enemy should investigate the noise instead of tracking the hidden player")
	}
	for range searchTurns {
		g.Act(Wait, Point{})
	}
	if e.Alerted() || e.Pos != sound {
		t.Fatal("enemy should lose the trail after searching the noise location")
	}
}
