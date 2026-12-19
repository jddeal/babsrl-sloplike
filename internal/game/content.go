package game

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"stalkerl/content"
)

type Appearance struct {
	Name              string            `json:"name"`
	Glyph             string            `json:"glyph"`
	Description       string            `json:"description"`
	Tags              []string          `json:"tags"`
	ArtFile           string            `json:"art"`
	ColorText         string            `json:"color"`
	PaletteText       map[string]string `json:"art_palette"`
	BackgroundText    string            `json:"background"`
	Color, Background uint32            `json:"-"`
	Art               string            `json:"-"`
	Palette           map[rune]uint32   `json:"-"`
	Picture           *content.Picture  `json:"-"`
}

type EnemyInfo struct {
	Appearance
	HP             int             `json:"hp"`
	Faction        string          `json:"faction"`
	Weapon         string          `json:"weapon"`
	PhysicalAttack *PhysicalAttack `json:"physical_attack"`
	Loot           []LootDrop      `json:"loot"`
	weapon         Item
}

type PhysicalAttack struct {
	MinDamage int  `json:"min_damage"`
	MaxDamage int  `json:"max_damage"`
	Accuracy  *int `json:"accuracy"`
	Cooldown  int  `json:"cooldown"`
}

type LootDrop struct {
	Item     string `json:"item"`
	Chance   int    `json:"chance"`
	Roll     int    `json:"roll"`
	Min      int    `json:"min"`
	Max      int    `json:"max"`
	resolved Item
}

type TerrainInfo struct {
	Traits []string `json:"traits"`
	Appearance
	Cover              int    `json:"cover"`
	OpensInto          string `json:"opens_into"`
	BlastReplacement   string `json:"blast_replacement"`
	BurnReplacement    string `json:"burn_replacement"`
	opens, blast, burn Tile
	flags              terrainFlags
}

type spawnInfo struct {
	Enemy  string `json:"enemy"`
	Weapon string `json:"weapon"`
	weapon Item
}

type spawnGroups struct {
	Near []spawnInfo `json:"near"`
	Far  []spawnInfo `json:"far"`
}

type factionInfo struct {
	Name          string         `json:"name"`
	StartingPack  map[string]int `json:"starting_pack"`
	Weapon        string         `json:"weapon"`
	Armor         string         `json:"armor"`
	Health        int            `json:"health"`
	pack          Pack
	weapon, armor Item
	patch         Item
}

type definitions struct {
	factions map[string]factionInfo
	items    [itemCount]ItemInfo
	enemies  map[string]EnemyInfo
	tiles    [256]TerrainInfo
	spawns   spawnGroups
}

var catalog, embeddedContentError = readContent(content.Files)

// EmbeddedContentError reports invalid content compiled into the game.
func EmbeddedContentError() error { return embeddedContentError }

// LoadContent selects loose content before any games or renderers are created.
// A failed load leaves the embedded definitions in use.
func LoadContent(files fs.FS) error {
	data, err := readContent(files)
	if err == nil {
		catalog = data
	}
	return err
}

// ValidateContent checks a content tree without changing the active catalog.
func ValidateContent(files fs.FS) error {
	_, err := readContent(files)
	return err
}

func readJSON(files fs.FS, name string, value any) error {
	f, err := files.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected a single JSON value")
	}
	return nil
}

func readDefinitions[T any](files fs.FS, dir string, apply func(string, *T) error) error {
	entries, err := fs.ReadDir(files, dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".json" {
			continue
		}
		file := path.Join(dir, entry.Name())
		var value T
		if err := readJSON(files, file, &value); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if err := apply(strings.TrimSuffix(entry.Name(), ".json"), &value); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

func parseColor(s string) (uint32, error) {
	if len(s) != 7 || s[0] != '#' {
		return 0, fmt.Errorf("expected color #RRGGBB, got %q", s)
	}
	n, err := strconv.ParseUint(s[1:], 16, 24)
	return uint32(n), err
}

const (
	portraitColumns = 44
	portraitRows    = 12
)

func (a *Appearance) load(files fs.FS) error {
	if strings.TrimSpace(a.Name) == "" || !utf8.ValidString(a.Glyph) || utf8.RuneCountInString(a.Glyph) != 1 || strings.TrimSpace(a.Glyph) == "" {
		return fmt.Errorf("need a name and one visible glyph")
	}
	var err error
	if a.Color, err = parseColor(a.ColorText); err != nil {
		return err
	}
	if a.BackgroundText != "" {
		if a.Background, err = parseColor(a.BackgroundText); err != nil {
			return err
		}
	}
	if a.ArtFile == "" {
		return nil
	}
	if !strings.HasPrefix(a.ArtFile, "art/") || !fs.ValidPath(a.ArtFile) {
		return fmt.Errorf("invalid art path %q", a.ArtFile)
	}
	raw, err := fs.ReadFile(files, a.ArtFile)
	if err != nil {
		return err
	}
	switch path.Ext(a.ArtFile) {
	case ".txt":
		if !utf8.Valid(raw) {
			return fmt.Errorf("%s: art must be UTF-8", a.ArtFile)
		}
		a.Art = strings.TrimSuffix(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
		lines := strings.Split(a.Art, "\n")
		if len(lines) > portraitRows {
			return fmt.Errorf("%s: portrait exceeds %d rows", a.ArtFile, portraitRows)
		}
		for _, line := range lines {
			if utf8.RuneCountInString(line) > portraitColumns || strings.ContainsRune(line, '\t') {
				return fmt.Errorf("%s: portrait needs spaces and at most %d columns", a.ArtFile, portraitColumns)
			}
		}
	case ".xp":
		a.Picture, err = content.ReadXP(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", a.ArtFile, err)
		}
		if a.Picture.Width > portraitColumns || a.Picture.Height > portraitRows {
			return fmt.Errorf("%s: portrait exceeds %dx%d cells", a.ArtFile, portraitColumns, portraitRows)
		}
	default:
		return fmt.Errorf("unsupported art format %q", a.ArtFile)
	}
	a.Palette = make(map[rune]uint32, len(a.PaletteText))
	for glyph, color := range a.PaletteText {
		r, size := utf8.DecodeRuneInString(glyph)
		if size == 0 || size != len(glyph) {
			return fmt.Errorf("invalid palette glyph %q", glyph)
		}
		n, err := parseColor(color)
		if err != nil {
			return err
		}
		a.Palette[r] = n
	}
	return nil
}

var builtInItems = map[string]Item{
	"pm": PM, "carbine": Carbine, "jacket": Jacket, "vest": Vest, "medkit": Medkit,
	"bandage": Bandage, "rations": Rations, "rounds": Rounds, "rdg1": RDG1, "rdg5": RDG5,
	"meat": Meat, "bandit_badge": BanditBadge, "headlamp": Headlamp, "nvgs": NVGs, "chem_light": ChemLight, "knife": Knife,
	"binoculars": Binoculars,
}

var builtInTerrain = map[string]Tile{
	"grass": Grass, "sedge": Sedge, "road": Road, "reeds": Reeds, "water": Water,
	"bridge": Bridge, "tree": Tree, "wall": Wall, "rock": Rock, "dry_grass": DryGrass,
	"wood_wall": WoodWall, "door": Door, "crate": Crate, "ash": Ash,
	"rusted_vehicle": RustedVehicle, "warehouse_floor": WarehouseFloor, "campfire": Campfire, "stash": Stash,
}

func readContent(files fs.FS) (definitions, error) {
	var data definitions
	data.items[None].Name = "None"
	items := make(map[string]Item)
	nextItem := firstCustomItem
	err := readDefinitions(files, "items", func(id string, item *ItemInfo) error {
		index, builtIn := builtInItems[id]
		if !builtIn {
			if nextItem >= itemCount {
				return fmt.Errorf("item capacity of %d reached", itemCount-1)
			}
			index = Item(nextItem)
			nextItem++
		}
		if err := item.Appearance.load(files); err != nil {
			return err
		}
		if err := item.validate(); err != nil {
			return err
		}
		data.items[index], items[id] = *item, index
		return nil
	})
	if err != nil {
		return data, err
	}
	for key := range builtInItems {
		// Older editable content packs predate the binoculars.
		if _, ok := items[key]; !ok && key != "binoculars" {
			return data, fmt.Errorf("items/%s.json: required item is missing", key)
		}
	}
	for id, index := range items {
		info := &data.items[index]
		if info.AmmoStack < 0 || (info.AmmoStack > 0 && (info.IsWeapon() || info.Caliber == "")) {
			return data, fmt.Errorf("items/%s.json: invalid ammunition definition", id)
		}
		if info.Magazine > 0 {
			ammoID := info.AmmoID
			if ammoID == "" {
				ammoID = "rounds"
			}
			info.ammo = items[ammoID]
			if info.ammo == None || data.items[info.ammo].AmmoStack == 0 {
				return data, fmt.Errorf("items/%s.json: invalid ammo reference %q", id, ammoID)
			}
		} else if info.AmmoID != "" {
			return data, fmt.Errorf("items/%s.json: ammo requires a magazine", id)
		}
	}
	if !data.items[Knife].Melee {
		return data, fmt.Errorf("items/knife.json: the fallback knife must be a melee weapon")
	}
	if data.tiles, err = loadTerrain(files); err != nil {
		return data, err
	}
	if data.factions, err = loadFactions(files, items, data.items); err != nil {
		return data, err
	}
	for _, id := range slices.Sorted(maps.Keys(data.factions)) {
		faction := data.factions[id]
		if id == "bandits" {
			faction.patch = BanditBadge
		} else {
			if nextItem >= itemCount {
				return data, fmt.Errorf("item capacity reached adding the %s faction patch", faction.Name)
			}
			faction.patch = nextItem
			data.items[nextItem] = ItemInfo{
				Appearance: Appearance{
					Name: faction.Name + " patch", Glyph: "$",
					Description: "A faction patch from " + faction.Name + ".", Color: 0xbcb082,
				},
				Category: "TROPHY",
			}
			nextItem++
		}
		data.items[faction.patch].factionPatch = faction.Name
		data.factions[id] = faction
	}
	if data.enemies, err = loadEnemies(files, items, data.items, data.factions); err != nil {
		return data, err
	}
	if err := readJSON(files, "spawns.json", &data.spawns); err != nil {
		return data, fmt.Errorf("spawns.json: %w", err)
	}
	if len(data.spawns.Near) < 2 || len(data.spawns.Near) > 12 || len(data.spawns.Far) > 20 {
		return data, fmt.Errorf("spawns.json: expected 2–12 near spawns and at most 20 far spawns")
	}
	for _, group := range [][]spawnInfo{data.spawns.Near, data.spawns.Far} {
		for i := range group {
			e, ok := data.enemies[group[i].Enemy]
			if !ok {
				return data, fmt.Errorf("spawns.json: unknown enemy %q", group[i].Enemy)
			}
			group[i].weapon = e.weapon
			if id := group[i].Weapon; id != "" {
				weapon, ok := items[id]
				if !ok || !data.items[weapon].IsWeapon() || e.PhysicalAttack != nil {
					return data, fmt.Errorf("spawns.json: invalid weapon %q for %s", id, group[i].Enemy)
				}
				group[i].weapon = weapon
			}
		}
	}
	return data, nil
}

func (i *ItemInfo) validate() error {
	for _, name := range i.FireModes {
		mode, ok := map[string]FireMode{"single": Single, "burst": Burst, "auto": Auto}[name]
		if !ok {
			return fmt.Errorf("unknown fire mode %q", name)
		}
		i.Modes = append(i.Modes, mode)
	}
	if i.Heal < 0 || i.Range < 0 || i.ThrowRange < 0 || i.ImpactDamage < 0 || i.Vision < 0 ||
		i.Protection < 0 || i.Magazine < 0 || i.MinDamage < 0 || i.MaxDamage < i.MinDamage {
		return fmt.Errorf("invalid item stats")
	}
	if i.Accuracy < 0 || i.AccuracyFalloff < 0 || i.CrouchAccuracyBonus < 0 ||
		i.BreathAccuracyBonus < 0 || i.Recoil < 0 || i.Cooldown < 0 {
		return fmt.Errorf("invalid weapon accuracy or cooldown")
	}
	if i.IsWeapon() && (i.MinDamage < 1 || (i.Melee && i.Magazine > 0) ||
		(i.Magazine > 0 && i.Range < 1)) {
		return fmt.Errorf("invalid melee or ranged weapon stats")
	}

	if i.Use != "" && i.Use != "heal" && i.Use != "eat" {
		return fmt.Errorf("unknown use behavior %q", i.Use)
	}
	if (i.Heal > 0) != (i.Use != "") {
		return fmt.Errorf("healing items need an eat or heal behavior and a positive heal value")
	}
	switch i.Landing {
	case "":
	case "light", "smoke", "blast":
		if i.EffectRadius < 1 || i.EffectRadius > max(Width, Height) ||
			(i.Landing != "blast" && i.EffectDuration < 1) ||
			(i.Landing == "blast" && (i.EffectDamage < 1 || i.EffectFalloff < 0)) {
			return fmt.Errorf("invalid %s effect stats", i.Landing)
		}
	default:
		return fmt.Errorf("unknown landing behavior %q", i.Landing)
	}
	return nil
}

func loadTerrain(files fs.FS) ([256]TerrainInfo, error) {
	var tiles [256]TerrainInfo
	ids := make(map[string]Tile)
	next := 128
	register := func(id string, info *TerrainInfo, source fs.FS) error {
		tile, builtIn := builtInTerrain[id]
		if !builtIn {
			if next >= len(tiles) {
				return fmt.Errorf("terrain capacity reached")
			}
			tile = Tile(next)
			next++
		}
		if err := info.Appearance.load(source); err != nil {
			return err
		}
		if info.Cover < 0 || info.Cover > 2 {
			return fmt.Errorf("cover must be between 0 and 2")
		}
		for _, trait := range info.Traits {
			flag, ok := terrainTags[trait]
			if !ok {
				return fmt.Errorf("unknown terrain trait %q", trait)
			}
			info.flags |= flag
		}
		tiles[tile], ids[id] = *info, tile
		return nil
	}
	err := readDefinitions(files, "terrain", func(id string, info *TerrainInfo) error {
		return register(id, info, files)
	})
	if err != nil {
		return tiles, err
	}
	for id := range builtInTerrain {
		if ids[id] == 0 {
			switch builtInTerrain[id] {
			case RustedVehicle, WarehouseFloor, Campfire, Stash:
				var info TerrainInfo
				if err := readJSON(content.Files, "terrain/"+id+".json", &info); err != nil {
					return tiles, err
				}
				if err := register(id, &info, content.Files); err != nil {
					return tiles, err
				}
				continue
			}
			return tiles, fmt.Errorf("terrain/%s.json: required terrain is missing", id)
		}
	}
	for id, tile := range ids {
		info := &tiles[tile]
		info.burn = Ash
		for _, ref := range []struct {
			id     string
			target *Tile
		}{{info.OpensInto, &info.opens}, {info.BlastReplacement, &info.blast}, {info.BurnReplacement, &info.burn}} {
			if ref.id != "" {
				*ref.target = ids[ref.id]
				if *ref.target == 0 {
					return tiles, fmt.Errorf("terrain/%s.json: unknown replacement %q", id, ref.id)
				}
			}
		}
	}
	return tiles, nil
}

func loadFactions(files fs.FS, items map[string]Item, stats [itemCount]ItemInfo) (map[string]factionInfo, error) {
	factions := make(map[string]factionInfo)
	err := readDefinitions(files, "factions", func(id string, f *factionInfo) error {
		if strings.TrimSpace(f.Name) == "" || f.Health < 0 || f.Health > 100 {
			return fmt.Errorf("faction needs a name and health between 0 and 100")
		}
		for key, quantity := range f.StartingPack {
			item := items[key]
			if item == None || quantity < 1 {
				return fmt.Errorf("invalid starting stack %q", key)
			}
			f.pack[item] = quantity
		}
		for _, gear := range []struct {
			id    string
			out   *Item
			valid func(ItemInfo) bool
		}{
			{f.Weapon, &f.weapon, func(i ItemInfo) bool { return i.Magazine > 0 }},
			{f.Armor, &f.armor, func(i ItemInfo) bool { return i.Protection > 0 }},
		} {
			if gear.id == "" {
				continue
			}
			item := items[gear.id]
			if item == None || f.pack[item] == 0 || !gear.valid(stats[item]) {
				return fmt.Errorf("invalid starting equipment %q", gear.id)
			}
			*gear.out = item
		}
		factions[id] = *f
		return nil
	})
	if err == nil {
		for _, faction := range PlayableFactions() {
			if factions[string(faction)].Health == 0 {
				return nil, fmt.Errorf("factions/%s.json: a starting faction with positive health is required", faction)
			}
		}
	}
	return factions, err
}

func loadEnemies(files fs.FS, items map[string]Item, stats [itemCount]ItemInfo, factions map[string]factionInfo) (map[string]EnemyInfo, error) {
	enemies := make(map[string]EnemyInfo)
	err := readDefinitions(files, "enemies", func(id string, enemy *EnemyInfo) error {
		if err := enemy.Appearance.load(files); err != nil {
			return err
		}
		if _, ok := factions[enemy.Faction]; !ok {
			return fmt.Errorf("unknown faction %q", enemy.Faction)
		}
		if enemy.HP <= 0 {
			return fmt.Errorf("HP must be positive")
		}
		a := enemy.PhysicalAttack
		if (a != nil) == (enemy.Weapon != "") {
			return fmt.Errorf("specify exactly one of weapon and physical_attack")
		}
		if a != nil && (a.MinDamage < 1 || a.MaxDamage < a.MinDamage || a.Cooldown < 0 ||
			(a.Accuracy != nil && (*a.Accuracy < 0 || *a.Accuracy > 100))) {
			return fmt.Errorf("invalid physical_attack stats")
		}
		if enemy.Weapon != "" {
			enemy.weapon = items[enemy.Weapon]
			if enemy.weapon == None || !stats[enemy.weapon].IsWeapon() {
				return fmt.Errorf("invalid weapon %q", enemy.Weapon)
			}
		}
		for i := range enemy.Loot {
			drop := &enemy.Loot[i]
			drop.resolved = items[drop.Item]
			if drop.resolved == None && drop.Item != "equipped_weapon" && drop.Item != "equipped_ammo" {
				return fmt.Errorf("unknown loot item %q", drop.Item)
			}
			if drop.Roll < 0 || drop.Chance < 0 || drop.Chance > drop.Roll || drop.Min < 1 || drop.Max < drop.Min {
				return fmt.Errorf("invalid loot quantities or chance for %q", drop.Item)
			}
		}
		enemies[id] = *enemy
		return nil
	})
	if err == nil && enemies["rat"].HP == 0 {
		err = fmt.Errorf("enemies/rat.json: required enemy is missing")
	}
	return enemies, err
}
