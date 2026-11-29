package art

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
)

// What can be wrong with a pack's city (pack/load.rs:107-185, 352-396).
var (
	errNoMaterial    = errors.New("which is no material")
	errNoMaterialKey = errors.New("names no key for")
	errNotOpaque     = errors.New("is not an opaque key of [palette]")
	errSharedKey     = errors.New("draws two materials in")
	errNoPlanes      = errors.New("names no planes to stand in")
	errNoCityPlane   = errors.New(`the planes are "mid" and "near"`)
	errOneFrame      = errors.New("it must have exactly one")
	errOffMaterials  = errors.New("outside its [city] materials")
	errNoDensity     = errors.New("names no density")
)

// Material is what a building's pixel is made of: a painter colors each by the
// plane it stands in and the hour.
type Material int

// The materials, as [city] names them.
const (
	// Facade is the lit face of a wall.
	Facade Material = iota
	// Shade is the face turned from the light.
	Shade
	// Roof is a roof line or cornice.
	Roof
	// Glass is a window's glass: each 4-connected run of it is one window.
	Glass
	// Mullion is the frame between panes.
	Mullion
	// Detail is rooftop plant: a tank, a mast, a unit.
	Detail
	// Sign is a sign's panel, lit after dark.
	Sign
)

// The manifest's tables of the city, which its errors name.
const (
	cityTable      = "city"
	buildingsTable = "buildings"
)

// Materials is every material, in declaration order.
var Materials = [...]Material{Facade, Shade, Roof, Glass, Mullion, Detail, Sign}

var materialNames = [...]string{
	Facade: "facade", Shade: "shade", Roof: "roof", Glass: "glass",
	Mullion: "mullion", Detail: "detail", Sign: "sign",
}

// Name is the material's name as [city] keys it.
func (m Material) Name() string { return materialNames[m] }

// CityPlane is a depth a pack's building may stand in.
type CityPlane int

// The pack's planes.
const (
	// MidPlane is the middle distance.
	MidPlane CityPlane = iota
	// NearPlane is the nearest buildings, their feet below the sill.
	NearPlane
)

// cityPlaneNamed is the plane a [buildings] entry names.
func cityPlaneNamed(name string) (CityPlane, bool) {
	switch name {
	case "mid":
		return MidPlane, true
	case "near":
		return NearPlane, true
	}
	return 0, false
}

// Building is one building of the city behind the office's windows, from
// [buildings.<name>]: its one-frame art, drawn only in the [city] materials, the
// planes it may stand in, and its windows.
type Building struct {
	Name   string
	Planes []CityPlane
	Art    *Sprite
	// Windows is each 4-connected run of the glass key, in the raster order of
	// its first cell, its cells sorted by x then y (pack/load.rs:398).
	Windows [][]image.Point
}

// StandsIn reports whether the building may stand in p.
func (b *Building) StandsIn(p CityPlane) bool { return slices.Contains(b.Planes, p) }

// Size is the building's width and height: its art's.
//
//nolint:gocritic // the results are w and h; nonamedreturns bars naming them
func (b *Building) Size() (int, int) {
	f := b.Art.FrameAt(0)
	return f.W(), f.H()
}

// Buildings is the pack's buildings, in name order.
func (k *Pack) Buildings() []*Building { return k.buildings }

// CityKey is the palette key m is drawn in, from [city].
func (k *Pack) CityKey(m Material) rune { return k.cityKeys[m] }

// buildCity reads [city] and [buildings]; a pack needs its [city]. A density
// variant (`name@Nx`) is skipped: its art is not embedded.
//
// Over base, a pack without [city] keeps base's keys, and its [buildings] replace
// base's by name.
func (k *Pack) buildCity(base *Pack, city map[string]string, buildings map[string]buildingToml, read func(string) (string, error)) error {
	if base != nil && len(city) == 0 {
		k.cityKeys = base.cityKeys
	} else {
		keys, err := cityKeys(city, k.palette)
		if err != nil {
			return err
		}
		k.cityKeys = keys
	}
	if base != nil {
		for _, b := range base.buildings {
			if _, replaced := buildings[b.Name]; !replaced {
				k.buildings = append(k.buildings, b)
			}
		}
	}
	// by name, as the reference's BTreeMap: the planes' kits are in this order
	for _, name := range sortedKeys(buildings) {
		if _, density, cut := strings.CutLast(name, "@"); cut {
			if !isDensity(density) {
				return inTable(buildingsTable+"."+name, "", fmt.Errorf("[buildings] key %q %w", name, errNoDensity))
			}
			continue
		}
		b, err := k.readBuilding(name, buildings[name], read)
		if err != nil {
			return err
		}
		k.buildings = append(k.buildings, b)
	}
	// the planes' kits are in name order, base's buildings among them
	slices.SortStableFunc(k.buildings, func(a, b *Building) int { return strings.Compare(a.Name, b.Name) })
	return nil
}

// cityKeys is the key of each material, checked: every [city] name a material,
// every material there, each key one character and opaque in p, no key shared.
func cityKeys(city map[string]string, p *Palette) ([len(Materials)]rune, error) {
	var keys [len(Materials)]rune
	for _, name := range sortedKeys(city) {
		if !slices.Contains(materialNames[:], name) {
			return keys, inTable(cityTable, name, fmt.Errorf("[city] names %q, %w", name, errNoMaterial))
		}
	}
	for _, m := range Materials {
		v, ok := city[m.Name()]
		if !ok {
			return keys, inTable(cityTable, "", fmt.Errorf("[city] %w %s", errNoMaterialKey, m.Name()))
		}
		key, err := singleKey(v, "[city] "+m.Name())
		if err != nil {
			return keys, inTable(cityTable, m.Name(), err)
		}
		if px, ok := p.Get(key); !ok || !px.Opaque {
			return keys, inTable(cityTable, m.Name(), fmt.Errorf("[city] %s %q %w", m.Name(), key, errNotOpaque))
		}
		if i := slices.Index(keys[:m], key); i >= 0 {
			return keys, inTable(cityTable, m.Name(),
				fmt.Errorf("[city] %w %q: %s and %s", errSharedKey, key, Material(i).Name(), m.Name()))
		}
		keys[m] = key
	}
	return keys, nil
}

// readBuilding is the building [buildings.<name>] t declares, its art read
// through read.
func (k *Pack) readBuilding(name string, t buildingToml, read func(string) (string, error)) (*Building, error) {
	table := buildingsTable + "." + name
	if len(t.Planes) == 0 {
		return nil, inTable(table, "planes", fmt.Errorf("building %q %w", name, errNoPlanes))
	}
	planes := make([]CityPlane, 0, len(t.Planes))
	for _, p := range t.Planes {
		cp, ok := cityPlaneNamed(p)
		if !ok {
			return nil, inTable(table, "planes", fmt.Errorf("building %q stands in %q: %w", name, p, errNoCityPlane))
		}
		planes = append(planes, cp)
	}
	parts, have, err := k.readFrames([]string{t.Sprite}, read)
	if err != nil {
		return nil, inTable(table, "sprite", err)
	}
	if have != 1 {
		return nil, inTable(table, "sprite", fmt.Errorf("building %s has %d frames; %w", t.Sprite, have, errOneFrame))
	}
	s := parts[0]
	if err := k.drawsInMaterials(t.Sprite, s.indexed[0]); err != nil {
		return nil, inTable(table, "sprite", err)
	}
	glass, _ := k.palette.IndexOf(k.cityKeys[Glass])
	return &Building{Name: name, Planes: planes, Art: s, Windows: runsOf(s.indexed[0], glass)}, nil
}

// drawsInMaterials checks that every opaque pixel of f, from file, is drawn in a
// material's key: by palette index, since a material may share its color with
// another key.
func (k *Pack) drawsInMaterials(file string, f indexedFrame) error {
	drawn := make([]int, 0, len(Materials))
	for _, m := range Materials {
		if i, ok := k.palette.IndexOf(k.cityKeys[m]); ok {
			drawn = append(drawn, i)
		}
	}
	px := k.palette.Resolved()
	for i, idx := range f.idx {
		if int(idx) < len(px) && px[idx].Opaque && !slices.Contains(drawn, int(idx)) {
			return fmt.Errorf("building %s draws (%d, %d) %w", file, i%f.w, i/f.w, errOffMaterials)
		}
	}
	return nil
}

// runsOf is each 4-connected run of index in f: scanned by rows top down, each
// row west to east, an unseen cell starting a run; each run's cells sorted by x
// then y (pack/load.rs:398).
func runsOf(f indexedFrame, index int) [][]image.Point {
	seen := make([]bool, len(f.idx))
	var runs [][]image.Point
	for at := range f.idx {
		if seen[at] || int(f.idx[at]) != index {
			continue
		}
		seen[at] = true
		run := f.grow(image.Pt(at%f.w, at/f.w), index, seen)
		slices.SortFunc(run, func(a, b image.Point) int {
			return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
		})
		runs = append(runs, run)
	}
	return runs
}

// grow is the 4-connected run of index from start, marking each cell it takes
// in seen.
func (f indexedFrame) grow(start image.Point, index int, seen []bool) []image.Point {
	var run []image.Point
	stack := []image.Point{start}
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		run = append(run, c)
		for _, step := range [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := c.Add(step)
			if n.X < 0 || n.Y < 0 || n.X >= f.w || n.Y >= f.h {
				continue
			}
			if i := n.Y*f.w + n.X; !seen[i] && int(f.idx[i]) == index {
				seen[i] = true
				stack = append(stack, n)
			}
		}
	}
	return run
}
