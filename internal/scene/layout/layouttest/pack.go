package layouttest

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"testing/fstest"

	"tuios-office/assets"
	"tuios-office/internal/scene/art"
)

// officeDir is the office theme's directory in the embedded files.
const officeDir = "themes/office"

// errNoEntry is a name the office pack's catalog has no entry for.
var errNoEntry = errors.New("the office pack's catalog has no entry")

// OfficePackWithout is the office theme's pack with its catalog's entry called
// name cut from its manifest: a theme that lacks one piece, for the tests of
// what refuses one. It is parsed afresh from a copy of the theme's files, under
// the theme's own directory, so its theme is still office.
func OfficePackWithout(name string) (*art.Pack, error) {
	src, err := fs.ReadFile(assets.FS, officeDir+"/pack.toml")
	if err != nil {
		return nil, fmt.Errorf("reading the office pack: %w", err)
	}
	head := []byte("[furniture." + name + "]\n")
	start := bytes.Index(src, head)
	if start < 0 {
		return nil, fmt.Errorf("%w %s", errNoEntry, name)
	}
	end := len(src)
	if i := bytes.Index(src[start+len(head):], []byte("\n[")); i >= 0 {
		end = start + len(head) + i + 1
	}
	fsys := fstest.MapFS{officeDir + "/pack.toml": {Data: append(slices.Clone(src[:start]), src[end:]...)}}
	sprites, err := fs.Sub(assets.FS, officeDir+"/sprites")
	if err != nil {
		return nil, fmt.Errorf("reading the office sprites: %w", err)
	}
	err = fs.WalkDir(sprites, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(sprites, p)
		if err != nil {
			return fmt.Errorf("reading the sprite %s: %w", p, err)
		}
		fsys[officeDir+"/sprites/"+p] = &fstest.MapFile{Data: b}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the office sprites: %w", err)
	}
	return art.LoadPack(fsys, officeDir)
}
