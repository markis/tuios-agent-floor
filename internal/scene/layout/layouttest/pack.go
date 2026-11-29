package layouttest

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"testing/fstest"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
)

// officeDir is the office theme's directory in the embedded files.
const officeDir = "themes/office"

// What a test can ask of the office pack that it cannot give.
var (
	errNoEntry = errors.New("the office pack's catalog has no entry")
	errNotOnce = errors.New("the office pack's manifest does not say it once")
)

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
	return officePackOf(append(slices.Clone(src[:start]), src[end:]...))
}

// OfficePackWhere is the office theme's pack with the text from of its
// manifest written as to: a theme like the office's but for that one value,
// for the tests of what reads it from the pack. from must be in the manifest
// once. Like OfficePackWithout, its theme is still office.
func OfficePackWhere(from, to string) (*art.Pack, error) {
	src, err := fs.ReadFile(assets.FS, officeDir+"/pack.toml")
	if err != nil {
		return nil, fmt.Errorf("reading the office pack: %w", err)
	}
	if n := bytes.Count(src, []byte(from)); n != 1 {
		return nil, fmt.Errorf("%w: %q is in it %d times", errNotOnce, from, n)
	}
	return officePackOf(bytes.Replace(src, []byte(from), []byte(to), 1))
}

// officePackOf is the pack of manifest, with the office theme's sprites, in a
// copy of the theme's directory.
func officePackOf(manifest []byte) (*art.Pack, error) {
	fsys := fstest.MapFS{officeDir + "/pack.toml": {Data: manifest}}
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
