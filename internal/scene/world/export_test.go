package world

import (
	"io/fs"

	"tuios-office/internal/scene/art"
)

// LoadFrom is Load, of the themes in fsys, each pack loaded through pack.
func LoadFrom(fsys fs.FS, name string, pack func(fs.FS, string) (*art.Pack, error)) (*World, error) {
	return (&loader{fsys: fsys, pack: pack}).load(name)
}
