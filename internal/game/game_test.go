package game

import (
	"math/rand"
	"testing"
)

func arena() *Game {
	g := &Game{Player: pt(10, 10), HP: 100, Weapon: PM, Armor: Jacket, Loaded: [itemCount]int{PM: 8}, Pack: Pack{Rounds: 4, PM: 1, Jacket: 1}, Turn: 1, rng: rand.New(rand.NewSource(3))}
	for y := range g.Map {
		for x := range g.Map[y] {
			g.Map[y][x] = Grass
		}
	}
	g.Enemies = []*Enemy{{Pos: pt(15, 10), HP: 44, Kind: "bandit", Weapon: PM}, {Pos: pt(10, 14), HP: 16}}
	return g
}

func TestTargeting(t *testing.T) {
	g := arena()
	bandit, rat := g.Enemies[0], g.Enemies[1]
	g.Enemies = append(g.Enemies, &Enemy{Pos: pt(10+PM.Info().Range+1, 10), HP: 20})
	for _, want := range []*Enemy{rat, bandit, rat} {
		g.Cycle()
		if g.Target != want || g.Turn != 1 {
			t.Fatal("cycling should be nearest first, wrap and cost no turns")
		}
	}
	g.Map[12][10] = Tree
	g.Cycle()
	if g.Target != bandit {
		t.Fatal("target behind tree")
	}
	g.Map[10][12] = Wall
	g.Cycle()
	if g.Target != nil || g.Act(Fire, Point{}) || g.Loaded[g.Weapon] != PM.Info().Magazine || g.Turn != 1 {
		t.Fatal("no shot should be possible")
	}
}

func TestCover(t *testing.T) {
	g := arena()
	b := g.Enemies[0]
	g.Map[10][11] = Reeds
	if g.ShotCoverPenalty(b.Pos, g.Player, true) != 0 {
		t.Fatal("reeds should not stop bullets")
	}
	g.Map[10][11] = Crate
	g.Map[9][10] = Rock
	if got := g.ShotCoverPenalty(b.Pos, g.Player, false); got != 15 {
		t.Fatalf("wrong facing: %d", got)
	}
	if got := g.ShotCoverPenalty(b.Pos, g.Player, true); got != 25 {
		t.Fatalf("crouch failed: %d", got)
	}
	g.Map[10][11] = Rock
	if g.ShotCoverPenalty(b.Pos, g.Player, true) != 25 || !g.Visible(b.Pos) {
		t.Fatal("a rock protects without blocking sight")
	}
	base := g.Chance(b)
	g.Map[10][14] = Crate
	if g.Chance(b) != base-15 {
		t.Fatal("enemy should have directional cover too")
	}
	g.Act(Stance, Point{})
	if !g.Crouched || g.Chance(b) != base-15+12 {
		t.Fatal("stance should improve aim")
	}
	if g.Act(Move, pt(1, 0)) || !g.Crouched {
		t.Fatal("blocked move consumed an action")
	}
	g.Act(Move, pt(-1, 0))
	if !g.Crouched {
		t.Fatal("sneaking should keep the crouched stance")
	}
}

func TestFireReload(t *testing.T) {
	g := arena()
	g.Cycle()
	if !g.Act(Fire, Point{}) || g.Turn != 2 || g.Loaded[g.Weapon] != PM.Info().Magazine-1 {
		t.Fatal("shot must cost a round and a turn")
	}
	g.Loaded[g.Weapon] = 0
	if g.Act(Fire, Point{}) || g.Turn != 2 {
		t.Fatal("empty magazine consumed turn")
	}
	if !g.Act(Reload, Point{}) || g.Loaded[g.Weapon] != 4 || g.Pack[Rounds] != 0 || g.Turn != 3 {
		t.Fatal("partial reload failed")
	}
	if g.Act(Reload, Point{}) {
		t.Fatal("no ammo reload")
	}
}

func TestDiagonalCorners(t *testing.T) {
	g := arena()
	g.Map[10][11], g.Map[11][10] = Wall, Wall
	q := g.Player.Add(pt(1, 1))
	if g.Map.step(g.Player, q) || g.Visible(q) {
		t.Fatal("cannot cut through solid corners")
	}
	for _, tile := range []Tile{Rock, Tree} {
		g.Map[10][11], g.Map[11][10] = tile, Wall
		if !g.Map.step(g.Player, q) || g.Map.routes(g.Player)[q.Y][q.X] != 2 {
			t.Fatalf("a diagonal step past %c should be available to movement and routing", tile)
		}
	}
	g.Map[q.Y][q.X] = Rock
	if g.Map.step(g.Player, q) {
		t.Fatal("cannot step onto an obstacle")
	}
}

func TestSwamps(t *testing.T) {
	for seed := range int64(150) {
		g := New(seed)
		d := g.Map.routes(g.Player)
		if g.Exit.X != Width-1 || d[g.Exit.Y][g.Exit.X] == 0 {
			t.Fatalf("seed %d: unreachable exit %v", seed, g.Exit)
		}
		seen := map[Point]bool{g.Player: true, g.Exit: true}
		for _, e := range g.Enemies {
			if seen[e.Pos] || d[e.Pos.Y][e.Pos.X] == 0 || Distance(g.Player, e.Pos) <= 12 {
				t.Fatalf("seed %d: invalid spawn %v", seed, e.Pos)
			}
			seen[e.Pos] = true
		}
	}
}

func TestExitWinsBeforeEnemyResponse(t *testing.T) {
	g := arena()
	g.Exit = pt(11, 10)
	g.HP = 1
	g.Enemies[1].Pos = pt(11, 11)
	if !g.Act(Move, pt(1, 0)) || !g.Over() || g.HP != 1 || len(g.Enemies) == 0 {
		t.Fatal("entering exit must win immediately with enemies alive")
	}
	if g.Act(Wait, Point{}) {
		t.Fatal("run continued after escape")
	}
	g = arena()
	g.Enemies = nil
	if g.Over() {
		t.Fatal("clearing the map should not win")
	}
	g.HP = 0
	if !g.Over() || g.Act(Move, pt(1, 0)) {
		t.Fatal("death must stop play")
	}
}

func TestEnemyCondition(t *testing.T) {
	for _, tc := range []struct {
		hp   int
		want string
	}{
		{44, "Unhurt"}, {40, "Grazed"}, {30, "Wounded"}, {14, "Badly wounded"}, {1, "Critical"},
	} {
		e := Enemy{HP: tc.hp, Kind: "bandit"}
		if got := e.Condition(); got != tc.want {
			t.Errorf("hp %d: got %s, want %s", tc.hp, got, tc.want)
		}
	}
}

func TestSequentialAttacks(t *testing.T) {
	g := arena()
	a, b := g.Enemies[0], g.Enemies[1]
	b.Kind = "bandit"
	b.Weapon = PM
	b.HP = b.MaxHP()
	g.Target = a
	turn := g.Begin(Fire, Point{})
	for i, p := range []Point{g.Player, a.Pos, b.Pos} {
		if i > 0 && !turn.Advance() {
			t.Fatalf("missing shot %d", i)
		}
		if turn.Effect.Kind != Shot || turn.Effect.From != p || len(g.Log) != i || g.Turn != 1 {
			t.Fatalf("wrong timing for shot %d: %+v, messages %v", i, turn.Effect, g.Log)
		}
		if !turn.Advance() || turn.Effect.Kind != Impact || len(g.Log) != i+1 {
			t.Fatal("shot must resolve at impact")
		}
	}
	if turn.Advance() || g.Turn != 2 {
		t.Fatal("turn must finish exactly after the last enemy")
	}
}

func TestExamineCycle(t *testing.T) {
	g := arena()
	g.Exit = pt(11, 10)
	g.Cycle()
	aim, player := g.Target, g.Player
	g.Map[9][10] = Wall
	g.Corpses[8][10] = "Bandit" // Hidden behind a wall.
	g.Corpses[10][8] = "Rat"
	g.Corpses[10][26] = "Bandit" // Beyond sight.
	g.illuminate(pt(23, 10), 1, Glow)
	g.Enemies = append(g.Enemies, &Enemy{Pos: pt(23, 10), HP: 16}, &Enemy{Pos: pt(10, 7), HP: 16})
	g.ToggleExamine()
	for _, want := range []Point{pt(8, 10), pt(10, 14), pt(15, 10), pt(23, 10), pt(8, 10)} {
		g.Cycle()
		if *g.Cursor != want {
			t.Fatalf("wanted %v, got %v", want, *g.Cursor)
		}
	}
	if g.Act(Fire, Point{}) || g.Act(Move, pt(1, 1)) || g.Act(Wait, Point{}) {
		t.Fatal("spent turn in examine mode")
	}
	g.Look(pt(1, -1))
	if *g.Cursor != pt(9, 9) {
		t.Fatal("diagonal cursor movement failed")
	}
	g.Look(Point{})
	if *g.Cursor != player {
		t.Fatal("keypad 5 should return cursor to player")
	}
	g.ToggleExamine()
	if g.Cursor != nil || g.Target != aim || g.Player != player || g.Turn != 1 || g.Loaded[g.Weapon] != PM.Info().Magazine {
		t.Fatal("examine changed play state")
	}
}

func TestExamineEmptyAndBounds(t *testing.T) {
	g := arena()
	g.Enemies = nil
	g.ToggleExamine()
	for range Width {
		g.Look(pt(-1, -1))
	}
	g.Cycle()
	if *g.Cursor != pt(0, 0) {
		t.Fatal("empty cycle or cursor moved off map")
	}
}

func TestEnemyStepsAndBites(t *testing.T) {
	g := arena()
	g.Enemies = []*Enemy{{Pos: pt(11, 10), HP: 16}, {Pos: pt(10, 13), HP: 16}, {Pos: pt(11, 14), HP: 16}}
	turn := g.Begin(Wait, Point{})
	if !turn.Advance() || turn.Effect.Kind != Strike || g.HP >= 100 {
		t.Fatal("expected bite first")
	}
	if !turn.Advance() || turn.Effect.Kind != Step || g.Enemies[2].Pos != pt(11, 14) {
		t.Fatal("only the first moving rat should have moved")
	}
	if !turn.Advance() || turn.Effect.Kind != Step || g.Enemies[2].Pos == pt(11, 14) {
		t.Fatal("expected second step")
	}
	if turn.Advance() {
		t.Fatal("extra action")
	}
}
