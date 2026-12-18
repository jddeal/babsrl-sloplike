// Package content contains the default game content shipped with every build.
package content

import "embed"

//go:embed items enemies terrain factions art spawns.json
var Files embed.FS
