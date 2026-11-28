// Package assets embeds the bundled sprite pack: its manifest and the
// 1x `.sprite` frame files.
package assets

import "embed"

// FS holds pack.toml and every frame file at its root, the layout files
// under layouts/, and the themes under themes/.
//
//go:embed pack.toml *.sprite layouts/*.layout themes
var FS embed.FS
