package game

import "testing"

func TestMissKeepsOriginalRay(t *testing.T) {
	g := arena()
	target := g.Enemies[0]
	target.Pos = pt(13, 11)
	behind := g.Enemies[1]
	behind.Pos = pt(16, 12)
	shot := g.continueMiss(Effect{Kind: Shot, From: g.Player, To: target.Pos}, 12)
	if shot.To != behind.Pos || shot.Path[3] != target.Pos || shot.Delta != -12 {
		t.Fatalf("bad continued shot %+v", shot)
	}
	g.resolveAttack(shot)
	if behind.HP != 4 || target.HP != 44 {
		t.Fatal("wrong victim")
	}
	g.Map[11][14] = Wall
	shot = g.continueMiss(Effect{Kind: Shot, From: g.Player, To: target.Pos}, 12)
	if shot.To != pt(14, 11) || shot.Delta != 0 {
		t.Fatal("wall should stop bullet")
	}
	g.resolveAttack(shot)
	if behind.HP != 4 {
		t.Fatal("shot passed through wall")
	}
}

func TestBanditMissCanHitAnotherEnemy(t *testing.T) {
	g := arena()
	g.Enemies[1].Pos = pt(8, 10)
	shot := g.continueMiss(Effect{Kind: Shot, From: g.Enemies[0].Pos, To: g.Player}, 22)
	g.resolveAttack(shot)
	if len(g.Enemies) != 1 || g.HP != 100 {
		t.Fatal("bandit shot resolved against wrong actor")
	}
}

func TestMissExitsMap(t *testing.T) {
	g := arena()
	for _, p := range []Point{pt(0, 10), pt(10, 0), pt(0, 0)} {
		g.Enemies[0].Pos = p
		shot := g.continueMiss(Effect{Kind: Shot, From: g.Player, To: p}, 20)
		if shot.Delta != 0 || len(shot.Path) != 11 {
			t.Fatalf("miss at edge hit target at %v", p)
		}
	}
}
