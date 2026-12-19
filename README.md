# STALKERL

Choose **New Run** to cross a randomized Blackwater Swamp and extract through the bandit camp, or **Sandbox** to try the gear and enemies. Choose Loner, Duty, or Freedom to set your starting equipment. Use Up and Down to select and Enter to confirm.

## Play

| Key | Action |
| --- | --- |
| Numeric keypad | Tap or hold to move in eight directions. Bump an enemy to strike with your melee weapon. |
| Tab | Cycle visible enemies in weapon range, nearest first. |
| F | Fire at the selected enemy. The target stays selected while in range and in sight. |
| M | Switch carbine fire mode without spending a turn. |
| Hold Alt | Label visible items in cyan, corpses with loot in gold and empty corpses in gray. Other tiles turn grayscale. A number after `+` counts additional item types in the pile. |
| Hold Ctrl | Highlight breakable cover in yellow and unbreakable cover in green. Other map tiles turn grayscale. |
| B | Spend a turn holding your breath. The next shot gains 20 percentage points, capped at 100%. Moving cancels the bonus. |
| X | Enter examine mode. Press again to show or hide details on the opposite half of the map. Esc exits examine mode. |
| Keypad in examine | Move the cursor. 5 centers it on the player. |
| Tab in examine | Cycle visible enemies, corpses and supplies from nearest to farthest, including enemies beyond weapon range. |
| G | Search a corpse or stash underfoot, or collect ordinary ground supplies. |
| Letter or Up / Down in item lists | Select a stack to show its details and available actions. Tab and Shift+Tab change pages. |
| G or Enter in loot | Take the selected stack. |
| I | Open the floating inventory. Enter picks up ordinary supplies at your feet or opens corpse loot. |
| E in inventory | Equip or unequip the selected gear. |
| A in inventory | Apply the selected medical supply or eat the selected food. |
| D in inventory | Drop one item or up to eight reserve rounds. |
| T on the map | Open "Throw what?". Press a letter to aim that item, or browse with Up and Down and press Enter. |
| E on the map | Open the gear picker. Press a letter to equip or unequip that item, or browse with Up and Down and press Enter. |
| A on the map | Open the food and medicine picker. Press a letter to apply or eat the item, or browse with Up and Down and press Enter. |
| D on the map | Open the drop picker. Press a letter to drop the item, or browse with Up and Down and press Enter. |
| T in inventory | Aim the selected item directly. |
| Keypad while aiming | Move the cursor. Tab cycles enemies in range. Press 5 to recenter. |
| Enter while aiming a throw | Throw one item, spending a turn. Esc cancels for free. |
| Esc | Return from item actions to letter selection, close a list or help, leave examine mode or clear the target. |
| R | Reload the equipped weapon. |
| C | Toggle crouching. Stay crouched while moving to sneak. |
| 5, period, space | Wait one turn to gain up to two tiles of sight. |
| ? or H | Show or hide the controls. |
| Enter | Return to the start menu after escape or death. |
| F2 in Sandbox | Return to the start menu. |
| F3 in Sandbox | Toggle fog of war. Combat still checks line of sight. |
| F4 in Sandbox | Cycle daylight, night, and underground lighting. |

Moving, attacking, changing stance, waiting and reloading each cost a turn. Targeting is free. Rats (`r`) bite at close range. Bandits (`B`) can shoot once every two turns.

The swamps start with no enemies within 12 tiles of you. You can step diagonally past trees and boulders when the destination is walkable. Sealed wall corners still block movement.

## Stealth and noise

Crouching makes you harder to spot and cuts ordinary footstep noise from four tiles to one. Reeds and sedge muffle steps, while bridges and opening doors make them louder. The player panel shows the last action's noise radius before obstruction. Walls and other sight-blocking terrain halve the distance sound carries. Reloading and thrown items make small sounds. Gunfire alerts enemies within earshot as soon as you fire, and blasts draw attention to where they detonate.

The target panel shows **Unaware** or **Alerted**. Visible enemies flash amber when first alerted. Enemies investigate where they last saw or heard you and give up after six turns without a new sighting or sound.

Attacks play one at a time. Bullets travel along the firing line before damage is applied. A miss continues up to eight tiles past the target. It can hit another enemy, even when a bandit fired it. Trees, boulders and stone walls stop stray rounds. The carbine can penetrate wooden crates, doors and walls. The PM cannot. Red damage and green healing numbers float over the affected character and appear in the log. They show actual HP changes. Targeting and examining show enemy condition in words, from unhurt to critical.

## Sight and light

The full map stays fixed on screen. Sight reaches five tiles in a circle in daylight and 2.5 tiles at night or underground. Use Left or Right on the start menu to choose daylight or night for the swamp. Visible tiles appear in color, remembered terrain appears in grayscale and unexplored tiles stay dark. Look for the green `>` along the eastern edge.

Each turn spent waiting adds two tiles of sight up to the binoculars' range. When you move, tiles revealed by waiting stay visible while they remain within their surveyed radius and have a clear line of sight. Step out of that radius and the tile goes back to terrain memory. To reveal fresh terrain at the longer range, stop and wait again. Terrain and smoke still block sight, and waiting leaves daylight NVG blindness in effect.

Binoculars (`b`), the headlamp (`h`), and night vision goggles (`n`) share one equipment slot. In daylight, binoculars extend sight to ten tiles and NVGs blind the wearer. In darkness, the headlamp restores five tiles of sight and NVGs extend it to ten with a green tint. Press `I`, select the device by letter, and press `E` to equip or remove it.

Select a chem light (`l`) in the inventory and press `T`. Aim with the movement keys, then press `F` or Enter. It lights a radius of three tiles for 12 turns.

Both grenades briefly reveal the landing area before their effects apply. Firelight reaches four tiles, and chem lights reach three. Both fade with distance and can reveal terrain beyond normal sight. Player and enemy muzzle flashes light a 3×3 area around the shooter for an instant. Tiles lit only by a muzzle flash stay unexplored, and the flash leaves targeting unchanged. Walls and smoke still block light and sight.

## Sandbox

The west side has vertical columns for gear, healing items, and other supplies. Hold Alt for item names. Hits show damage after armor without reducing player HP. The east side has one enemy of each type. They stay in place, can attack, and respawn at full health after three further turns. A respawn waits for its tile to be clear.

## Bandit camp

The swamp's eastern exit leads into the camp with your health, gear, and ammunition intact. Rusted vehicles provide cover near a burning campfire. Search the warehouses for a stash of weapons and supplies. The camp's eastern exit completes the run.

## Equipment

Loners start with a PM pistol and field jacket. Duty starts with an AKM-74, 5.45×39mm ammo, and a patrol vest. Freedom starts with an L85A1, 5.56×45mm NATO ammo, a field jacket, and a headlamp. Each swamp contains an MK-9 carbine and a patrol vest. One is visible from the start. The other is farther out. Gear management is free. Equipping a replacement leaves the previous item in your pack. Dropping or throwing equipped gear removes it from its slot. Select spare gear to compare it to the equipped item. Green positive and red negative values show the differences. Armor previews show your remaining HP after the strongest bite or bandit shot.

| Symbol | Gear | Effect |
| --- | --- | --- |
| `→` | PM Pistol | 8 rounds, 11 tiles, 21-30 damage |
| `→` | MK-9 Carbine | 16 rounds, 14 tiles, 17-24 damage per round, single or burst |
| `→` | AKM-74 | 30 rounds, 5.45×39mm, single or auto |
| `→` | L85A1 | 30 rounds, 5.56×45mm NATO, single or auto |
| `[` | Field jacket | Reduces incoming damage by 3 |
| `[` | Patrol vest | Reduces incoming damage by 5 |

The MK-9 starts in single mode. Press `M` to switch to a three-round burst. The sidebar shows the active mode and first-shot accuracy. Each successive round loses another 10 percentage points of accuracy, down to 5%. Holding breath helps the first shot only. A burst spends one turn, fires what remains in the magazine and continues along the original line if the target falls early.

Ammo, medicine, grenades, and other supplies stack. Each piece of gear has its own inventory letter, and the list shows equipped status and quantity in separate columns. The PM and MK-9 share the 9×18mm reserve. The faction rifles use their own ammunition reserves. Each firearm type tracks one active magazine. Its spares are unloaded. Equipping a spare or picking up a second loaded gun of the same type moves the excess rounds to your reserve. Move into an enemy to attack with your equipped melee weapon or the fallback knife.

## Loot and score

Stand on a corpse (`%`) and press `G` to browse its contents for free. You can come back for anything you leave behind. Every enemy drops a patch for its faction. Rats can also drop edible mutant meat, and bandits can drop their gun and ammunition. Each bandit patch in your pack counts as one point toward the `$` total on the HUD and the final score.

## Supplies

Walk onto a supply and press `G` to collect it. A bandage is always one step east of the starting position. Managing items and aiming are free. Healing returns you to the map. If you're already at full health the item stays in your pack.

| Symbol | Item | Effect |
| --- | --- | --- |
| `+` | Medkit | Restores up to 35 HP |
| `+` | Bandage | Restores up to 12 HP |
| `&` | Tinned stew | Restores up to 8 HP |
| `m` | Mutant meat | Restores up to 6 HP |
| `$` | Bandit patch | One point while carried |
| `.` | 9x18mm ammunition | Adds rounds to the shared reserve |
| `s` | RDG-1 smoke grenade | Blocks sight and aimed fire for both sides |
| `*` | RDG-5 blast grenade | Deals 48 damage at the center, 32 one tile away and 16 at the edge |

## Throwing

Press `T` on the map to open the throw picker. Grenades and chem lights appear first in cyan, followed by ordinary items and gear. Press an item's letter to return to the map and aim, or browse with Up and Down and press Enter. Choose a landing spot and press Enter to throw. You can also press `T` on a selected item in the regular inventory. Browsing, aiming and canceling are free. The sidebar shows distance and throw range. Ordinary items deal light damage on a direct hit and land intact. Pick them up again with `G`. Throwing ammunition spends one loose round.

You can throw any item into darkness within its range. The preview accounts for visible obstacles only. Throws stop at the first enemy or fall short when they hit cover. An RDG-5 detonates directly on flammable cover. If ordinary gear would land in deep water or on the exit, it falls on the last tile where you can retrieve it.

Grenades travel up to nine tiles and activate on landing. RDG-1 smoke drifts randomly through neighboring open tiles, reaching up to three tiles away over three turns. It blocks sight on both sides, lingers and fades away after nine turns. Waiting advances the cloud. Browsing menus and holding overlay keys leave it unchanged.

The red RDG-5 preview shows the visible portion of the blast area. Armor reduces self-damage. The explosion destroys existing items and uncollected loot in the affected tiles. Enemies killed by that explosion drop their loot afterward. A wall shields the tile behind it from the blast that breaks it.

## Destruction and fire

An RDG-5 blast destroys bridge sections (`=`) in its radius, exposing impassable water. Wooden walls (`|`), doors (`D`), crates (`X`), trees and dry grass (`;`) turn to burning ash. Walk into an intact door to open it normally. Smoke grenades leave terrain intact.

Fire (`^`) deals 8 damage at the end of each of the next three turns and can spread up to two additional tiles through adjacent fuel. Charred tiles (`_`) remain passable. Water, rocks and stone walls (`#`) do not burn.

## Cover

The grid mirrors the eight neighboring tiles. Its center shows `S` for standing or `C` for crouched. Red `.` means open, yellow `+` means breakable and green `#` means unbreakable. Reeds and grass offer no physical protection.

Fragile and solid cover both subtract 15 percentage points from the shooter's hit chance against a standing defender or 25 against a crouched defender. Crouching also subtracts 8 points on its own. These modifiers apply before the hit chance limits. Cover counts on the last tile an incoming shot crosses, and the target panel shows the directional penalty for both sides. You can see and shoot over crates and rocks. Trees, closed doors and walls block sight. A shot that strikes wooden cover can continue through it if fired by the carbine.

## Editing content

Item and enemy stats, descriptions, portraits, terrain traits, and starting gear live in [content/](content/README.md). Run `make validate-content` after editing.

## Build

Use Go 1.25 or later and GNU Make. On an Ubuntu or Debian desktop with GCC and the X11 runtime libraries, you can fetch the missing development headers locally without sudo.

```sh
make linux-deps
make run
```

Run `make linux-deps` once per checkout if you see a missing header such as `X11/Xlib.h`. It downloads packages using APT and extracts them into the Git-ignored `.deps/linux/` directory. Both `make run` and `make linux` pick them up automatically. Skip this step if the system already has the development packages. Windows and web builds don't need them.

| Command | Output |
| --- | --- |
| `make test` | Headless game and renderer tests |
| `make linux` | `dist/linux/stalkerl` (build on Linux amd64) |
| `make windows` | `dist/windows/stalkerl.exe` (amd64, cross-compiles from Linux) |
| `make web` | Static site under `dist/web/` with the matching Go WASM runtime |
| `make all` | All three builds |
| `make serve` | Build the web version and serve it at http://127.0.0.1:8080 with Python 3 |

The browser build requires a keyboard and WebGL. Serve the directory over HTTP so the browser can fetch the WASM file.

## GitHub Pages

In your GitHub repository, open **Settings > Pages** and choose **GitHub Actions** as the source. Push the source including `.github/workflows/build.yml` to `main`, or run **Build and publish STALKERL** manually on that branch. The workflow tests the game, builds all three targets, uploads desktop binaries and deploys only `dist/web/`. Pull requests build and test without publishing. The site uses relative paths so it works under a repository subdirectory.

## Source

- `internal/game` contains the seeded world generator, turn rules, line of sight and combat.
- `internal/ui` draws the ASCII map and sidebar with Go Mono.
- `main.go` handles Ebitengine input, turn playback and display.
