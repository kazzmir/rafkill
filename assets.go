// Package rafkilldata embeds the original Rafkill assets for the Go edition.
package rafkilldata

import "embed"

//go:embed data/raptor.dat data/sound.dat data/fonts.dat data/[123].pck data/*.lev data/table.col data/intro.mod data/logosmoot.pcx data/buy-menu.pcx data/buy-scene.pcx music/*.xm
var Files embed.FS
