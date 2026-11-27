// Package rafkilldata embeds the original Rafkill assets for the Go edition.
package rafkilldata

import "embed"

//go:embed all:data music
var Files embed.FS
