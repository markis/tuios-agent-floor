// Package assets embeds the bundled sprite pack: its manifest and the
// 1x `.sprite` frame files.
package assets

import "embed"

// FS holds pack.toml and every frame file at its root.
//
//go:embed pack.toml *.sprite
var FS embed.FS
