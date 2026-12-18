package game

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"stalkerl/content"
)

func editableContent(t *testing.T) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	err := fs.WalkDir(content.Files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(content.Files, name)
		files[name] = &fstest.MapFile{Data: data}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestLooseContentChangesGame(t *testing.T) {
	old := catalog
	t.Cleanup(func() { catalog = old })
	files := editableContent(t)
	for _, edit := range []struct{ file, old, new string }{
		{"items/medkit.json", `"heal": 35`, `"heal": 21`},
		{"enemies/bandit.json", `"hp": 44`, `"hp": 79`},
		{"terrain/rock.json", `"cover": 2`, `"cover": 1`},
		{"factions/loner.json", `"medkit": 1`, `"medkit": 3`},
	} {
		f := files[edit.file]
		s := string(f.Data)
		if !strings.Contains(s, edit.old) {
			t.Fatalf("fixture %s does not contain %q", edit.file, edit.old)
		}
		f.Data = []byte(strings.Replace(s, edit.old, edit.new, 1))
	}
	if err := LoadContent(files); err != nil {
		t.Fatal(err)
	}
	g := New(71)
	if g.Pack[Medkit] != 3 || g.Enemies[0].HP != 79 || Rock.Cover() != 1 {
		t.Fatal("run did not use edited starting gear, enemy HP and terrain")
	}
	g.HP = 50
	if g.Consume(Medkit) != 21 {
		t.Fatal("healing did not use the edited item definition")
	}

	files["terrain/rock.json"].Data = []byte(strings.Replace(string(files["terrain/rock.json"].Data), "stops_rounds", "stops_round", 1))
	err := LoadContent(files)
	if err == nil || !strings.Contains(err.Error(), `terrain/rock.json: unknown terrain trait "stops_round"`) {
		t.Fatalf("expected actionable validation error, got %v", err)
	}
	if Medkit.Info().Heal != 21 || Rock.Cover() != 1 {
		t.Fatal("failed validation changed the active catalog")
	}
}

func TestArmedAttacksUseItemStats(t *testing.T) {
	old := catalog.items[PM]
	t.Cleanup(func() { catalog.items[PM] = old })
	weapon := &catalog.items[PM]
	weapon.MinDamage, weapon.MaxDamage = 9, 9
	weapon.Accuracy, weapon.AccuracyFalloff = 100, 0

	g := arena()
	enemy := g.Enemies[0]
	enemy.Pos = g.Player.Add(pt(2, 0))
	g.Target = enemy
	playerShot := g.Begin(Fire, Point{}).Effect
	if playerShot.Delta != -9 || g.Chance(enemy) != 95 {
		t.Fatalf("player must use item damage and accuracy: %+v", playerShot)
	}
	routes := g.Map.routes(g.Player)
	enemyShot := g.enemyAction(enemy, &routes)
	if enemyShot.Kind != Shot || enemyShot.Delta != -(9-Jacket.Info().Protection) {
		t.Fatalf("enemy must use the same item damage before armor: %+v", enemyShot)
	}
	weapon.Accuracy = 20
	if got := g.Chance(enemy); got != 20 {
		t.Fatalf("edited weapon accuracy did not affect the player: %d", got)
	}
	if got := g.rangedChance(enemy.Weapon.Info(), enemy.Pos, g.Player, false, false); got != 20 {
		t.Fatalf("edited weapon accuracy did not affect the enemy: %d", got)
	}
}

func TestItemMeleeAndInnatePhysicalAttacks(t *testing.T) {
	old := catalog.items[Knife]
	t.Cleanup(func() { catalog.items[Knife] = old })
	catalog.items[Knife].MinDamage, catalog.items[Knife].MaxDamage = 5, 5

	g := arena()
	enemy := g.Enemies[0]
	enemy.Pos = g.Player.Add(pt(1, 0))
	if strike := g.Begin(Move, pt(1, 0)).Effect; strike.Item != Knife || strike.Delta != -5 {
		t.Fatalf("player melee must use the knife definition: %+v", strike)
	}
	enemy.Weapon = Knife
	routes := g.Map.routes(g.Player)
	if strike := g.enemyAction(enemy, &routes); strike.Kind != Strike || strike.Item != Knife || strike.Delta != -(5-Jacket.Info().Protection) {
		t.Fatalf("armed enemy melee must use the knife definition: %+v", strike)
	}
	rat := g.Enemies[1]
	rat.Pos = g.Player.Add(pt(0, 1))
	if strike := g.enemyAction(rat, &routes); strike.Kind != Strike || strike.Item != None || strike.Delta > -(6-Jacket.Info().Protection) || strike.Delta < -(10-Jacket.Info().Protection) {
		t.Fatalf("rat should use its innate physical attack: %+v", strike)
	}
}
