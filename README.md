# STALKERL

Choose **New Run** to cross a randomized Blackwater Swamp and reach the eastern exit, or **Sandbox** to try the gear and enemies. Choose Loner, Duty, or Freedom to set your starting equipment. Use Up and Down to select and Enter to confirm.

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
| G | Search a corpse underfoot or collect ordinary ground supplies. |
| Up / Down in loot | Select a stack on the corpse. G or Enter takes it. Esc leaves the remaining items behind. |
| I | Toggle the floating inventory. Up and Down select an item and update its ASCII art and actions. |
| E in inventory | Equip or unequip the selected weapon, armor or optics, or eat the selected food. |
| U in inventory | Use the selected medical supply. |
| D in inventory | Drop one item or up to eight reserve rounds. |
| T on the map | Open "Throw what?". Use Up and Down to select an item and Enter to aim. |
| E on the map | Open the gear picker. Press Enter to equip or unequip the selected gear. |
| A on the map | Open the food and medicine picker. Press Enter to use the selected item. |
| T in inventory | Aim the selected item directly. |
| Keypad while aiming | Move the cursor. Tab cycles enemies in range. Press 5 to recenter. |
| F or Enter while aiming a throw | Throw one item, spending a turn. Esc cancels for free. |
| Esc | Close inventory or help, leave examine mode or clear the target. |
| R | Reload the equipped weapon. |
| C | Toggle standing and crouching. Moving stands you up. |
| 5, period, space | Wait one turn. |
| ? or H | Show or hide the controls. |
| Enter | Return to the start menu after escape or death. |
| F2 in Sandbox | Return to the start menu. |
| F3 in Sandbox | Toggle fog of war. Combat still checks line of sight. |

Moving, attacking, changing stance, waiting and reloading each cost a turn. Targeting is free. Shots alert nearby enemies. Rats (`r`) bite at close range. Bandits (`B`) can shoot once every two turns.

Attacks play one at a time. Bullets travel along the firing line before damage is applied. A miss continues up to eight tiles past the target. It can hit another enemy, even when a bandit fired it. Trees, boulders and stone walls stop stray rounds. The carbine can penetrate wooden crates, doors and walls. The PM cannot. Red damage and green healing numbers float over the affected character and appear in the log. They show actual HP changes. Targeting and examining show enemy condition in words, from unhurt to critical.

## Sight and light

The full map stays fixed on screen. Base sight extends five tiles. Visible tiles appear in color, remembered terrain appears in grayscale and unexplored tiles stay dark. Enemies and supplies only appear while in sight. Look for the green `>` along the eastern edge.

Pick up a headlamp (`h`) or night vision goggles (`n`) with `G`. Press `I`, select the device and press `E` to equip it. They share one slot. The lamp gives seven tiles of sight and NVGs give ten. The headlamp starts nearby and the goggles are farther into the swamp. NVGs render the entire game view in shades of green.

Select a chem light (`l`) in the inventory and press `T`. Aim with the movement keys, then press `F` or Enter. It lights a radius of three tiles for 12 turns.

Both grenades briefly reveal the landing area before their effects apply. Firelight reaches four tiles, and chem lights reach three. Both fade with distance and can reveal terrain beyond normal sight. Walls and smoke still block light and sight.

## Sandbox

The west side has vertical columns for gear, healing items, and other supplies. Hold Alt for item names. Hits show damage after armor without reducing player HP. The east side has one enemy of each type. They stay in place, can attack, and respawn at full health after three further turns. A respawn waits for its tile to be clear.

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

The PM and MK-9 share the 9×18mm reserve. The faction rifles use their own ammunition reserves. Each type keeps one active magazine when you swap. Spare copies are unloaded and are dropped or thrown first. Picking up a second loaded gun of the same type adds its rounds to your reserve. Move into an enemy to attack with your equipped melee weapon or the fallback knife.

## Loot and score

Stand on a corpse (`%`) and press `G` to browse its contents for free. You can come back for anything you leave behind. Rats can drop edible mutant meat. Bandits can drop their gun and ammunition. Each bandit always drops one faction badge. Each badge in your pack counts as one point toward the `$` total on the HUD and the final score. Dropping a badge lowers the score until you pick it up again.

## Supplies

Walk onto a supply and press `G` to collect it. A bandage is always one step east of the starting position. Managing items and aiming are free. Healing returns you to the map. If you're already at full health the item stays in your pack.

| Symbol | Item | Effect |
| --- | --- | --- |
| `+` | Medkit | Restores up to 35 HP |
| `+` | Bandage | Restores up to 12 HP |
| `&` | Tinned stew | Restores up to 8 HP |
| `m` | Mutant meat | Restores up to 6 HP |
| `$` | Bandit badge | One point while carried |
| `.` | 9x18mm ammunition | Adds rounds to the shared reserve |
| `s` | RDG-1 smoke grenade | Blocks sight and aimed fire for both sides |
| `*` | RDG-5 blast grenade | Deals 48 damage at the center, 32 one tile away and 16 at the edge |

## Throwing

Press `T` on the map to open the throw picker. Grenades and chem lights appear first in cyan, followed by ordinary items and gear. The selected row is gold. Press Enter to start aiming. You can also press `T` on a selected item in the regular inventory. Browsing, aiming and canceling are free. The sidebar shows distance and throw range. Ordinary items deal light damage on a direct hit and land intact. Pick them up again with `G`. Throwing ammunition spends one loose round.

You can throw any item into darkness within its range. The preview accounts for visible obstacles only. Throws stop at the first enemy or fall short when they hit cover. An RDG-5 detonates directly on flammable cover. If ordinary gear would land in deep water or on the exit, it falls on the last tile where you can retrieve it.

Grenades travel up to nine tiles and activate on landing. RDG-1 smoke drifts randomly through neighboring open tiles, reaching up to three tiles away over three turns. It blocks sight on both sides, lingers and fades away after nine turns. Waiting advances the cloud. Browsing menus and holding overlay keys leave it unchanged.

The red RDG-5 preview shows the visible portion of the blast area. Armor reduces self-damage. The explosion destroys existing items and uncollected loot in the affected tiles. Enemies killed by that explosion drop their loot afterward. A wall shields the tile behind it from the blast that breaks it.

## Destruction and fire

An RDG-5 blast destroys bridge sections (`=`) in its radius, exposing impassable water. Wooden walls (`|`), doors (`D`), crates (`X`), trees and dry grass (`;`) turn to burning ash. Walk into an intact door to open it normally. Smoke grenades leave terrain intact.

Fire (`^`) deals 8 damage at the end of each of the next three turns and can spread up to two additional tiles through adjacent fuel. Charred tiles (`_`) remain passable. Water, rocks and stone walls (`#`) do not burn.

## Cover

The grid mirrors the eight neighboring tiles. Its center shows `S` for standing or `C` for crouched. Red `.` means open, yellow `+` means breakable and green `#` means unbreakable. Reeds and grass offer no physical protection.

Both colors of cover reduce hit chance by 15 percentage points when standing and 25 when crouched. Cover applies from the last tile an incoming shot crosses. You can see and shoot over crates and rocks. Trees, closed doors and walls block sight. A shot that strikes wooden cover can continue through it if fired by the carbine.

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
