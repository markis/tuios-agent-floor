package world

import (
	"io/fs"

	"tuios-agent-floor/internal/scene/art"
)

// LoadFrom is Load, of the themes in fsys, each pack loaded through pack: in
// dir of fsys, over base, the pack of the theme it builds on (nil for none).
func LoadFrom(fsys fs.FS, name string, pack func(base *art.Pack, fsys fs.FS, dir string) (*art.Pack, error)) (*World, error) {
	return (&loader{fsys: fsys, pack: pack}).load(name)
}
