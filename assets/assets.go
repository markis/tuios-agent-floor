// Package assets embeds the built-in data: the layout files and the themes.
package assets

import (
	"embed"
	"io/fs"
)

//go:embed layouts/*.layout themes
var embedded embed.FS

// FS holds the layout files under layouts/ and the themes under themes/. A
// theme's directory holds its pack (pack.toml and the 1x `.sprite` frame files
// under sprites/) and its color variants (variants/). It is the embedded files,
// as an fs.FS so that a test can count what a process reads of them.
var FS fs.FS = embedded
