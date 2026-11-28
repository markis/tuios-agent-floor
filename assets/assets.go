// Package assets embeds the built-in data: the layout files and the themes.
package assets

import "embed"

// FS holds the layout files under layouts/ and the themes under themes/. A
// theme's directory holds its pack (pack.toml and the 1x `.sprite` frame files
// under sprites/) and its color variants (variants/).
//
//go:embed layouts/*.layout themes
var FS embed.FS
