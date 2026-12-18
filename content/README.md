# Editing game content

Edit the files here, run `make validate-content`, then restart `make run`.
You can also restart an existing desktop build with `-content ./content` to
preview edits without recompiling the game. Desktop and web release builds
embed this directory's game assets so they can run on their own.

JSON file names are IDs. For example, `items/medkit.json` is referenced as
`medkit` in loot tables and starting packs. Keep IDs stable when changing
display names. The shipped IDs used by the game and map generator must stay
present. To introduce a new enemy, add its definition and reference it in
`spawns.json`. Place new items by adding them to a faction's starting pack or
an enemy's loot table. New terrain can be used as a replacement for an
existing tile. The procedural generator still chooses which base terrain
types it places.

| Directory | Fields you can edit |
| --- | --- |
| `items/` | Display name, description, glyph, category, color, art, equipment and throw stats |
| `enemies/` | Display fields, HP, faction, weapon or innate physical attack, and loot |
| `terrain/` | Display fields, cover, traits, and terrain replacements |
| `factions/` | Display name and starting pack, weapon, armor, and health. The start menu lets you choose Loner, Duty, or Freedom. |
| `art/` | Portraits in UTF-8 text or REXPaint format |

## Behavior

Use `tags` for descriptive labels. Use the fields below for rules the game
executes. An existing behavior can be assigned to a new definition in JSON.
A new behavior needs an implementation in Go.

- Items can have `use: "heal"` or `use: "eat"` with a positive `heal` value.
  `landing` accepts `light`, `smoke`, and `blast`. The `effect_radius` applies
  to all three. A weapon with `penetrates_wood` can fire stray rounds through destructible cover. Lights and smoke use `effect_duration`. Blasts use
  `effect_damage` at the center and lose `effect_falloff` per tile.
- Weapon items define damage, base accuracy, distance falloff, range, aiming
  bonuses, recoil, and enemy cooldown. A weapon with `melee: true` strikes
  adjacent enemies. The player's fallback melee weapon is `items/knife.json`.
  Equip another melee weapon to replace it while keeping your firearm slot.
  A firearm’s `ammo` refers to an item with `ammo_stack` and `caliber`. Reloads,
  spare magazines, and loot marked `equipped_ammo` use that item’s reserve.
- Armed enemies reference a `weapon` item. A spawn may override that weapon.
  Rats and other animals or mutants can instead define a `physical_attack`
  with damage, cooldown, and optional accuracy. Omitted physical accuracy
  makes the attack always hit at close range.
- Enemy loot has a quantity range and an optional `chance` out of `roll`.
  Use `equipped_weapon` to drop the weapon the enemy spawned with.
- Terrain `traits` include `flammable`, `destructible`, `opaque`, `impassable`,
  `water`, `small_glyph`, and `stops_rounds`. A flammable tile becomes ash
  when ignited unless `burn_replacement` specifies another tile.
  `blast_replacement` sets the immediate result of a blast, such as
  `water` for a bridge. `opens_into` defines the replacement when entered.

The files in `schemas/` provide editor completion for each JSON file type.
Associate each schema with the matching directory in your editor's JSON
settings, such as `content/items/*.json` with `content/schemas/item.schema.json`.
The validator also checks cross-file references, artwork, and behavior-specific
constraints.

## Portraits

Set `art` in a definition to a path such as `art/medkit.txt`. Keep portraits
within 44 columns and 12 rows. Use spaces for alignment. A text portrait uses
the definition's `color` and can override individual glyph colors with
`art_palette`, as the medkit does for its cross.

In REXPaint, save a standard CP437 `.xp` file under `art/` and point `art` to
it. The game reads layers and cell colors directly. It treats magenta
background cells as transparent. To work in plain text instead, export with
Ctrl+T. That export keeps the characters and omits cell colors. Preview
your art in the game's examine or inventory panel to check it with the game
font. [REXPaint manual](https://www.gridsagegames.com/rexpaint/manual.txt)
