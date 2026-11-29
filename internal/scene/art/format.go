package art

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ErrNoFrames is a `.sprite` file that holds no `@frame` block.
var ErrNoFrames = errors.New("sprite file contains no frames")

// What a LineError's Kind can be.
var (
	errMarkOutside    = errors.New("lies outside its")
	errFrameNumber    = errors.New("@frame requires a number")
	errDataBefore     = errors.New("pixel data before any @frame")
	errDuplicateMark  = errors.New("a frame names each mark once, and one head")
	errMarkFields     = errors.New("@mark takes a name and a column and a row")
	errMarkName       = errors.New("is not lowercase letters, digits, '.' and '_'")
	errMarkCoordinate = errors.New("is not a pixel coordinate")
	errHeadView       = errors.New("names no view")
	errPixelToken     = errors.New("each pixel must be a single character")
	errUnknownKey     = errors.New("unknown palette key")
	errKeyPast        = fmt.Errorf("is past the %d a frame can index", PaletteCapacity)
	errTooManyRows    = fmt.Errorf("rows (maximum %d)", maxDim)
	errTooWide        = fmt.Errorf("exceeds the maximum %d", maxDim)
	errRagged         = errors.New("inconsistent row width")
	errNoRows         = errors.New("frame has no rows")
)

// LineError is a line of a `.sprite` file that is wrong. For a frame's shape
// Line is the row or mark at fault, or the `@frame` of a frame with no rows.
type LineError struct {
	Line int // 1-based
	Kind error
}

func (e *LineError) Error() string { return fmt.Sprintf("%s (line %d)", e.Kind, e.Line) }
func (e *LineError) Unwrap() error { return e.Kind }

const (
	maxDim   = 1<<16 - 1
	headMark = "head."
)

// HeadView is the way a frame's head faces the viewer, as its mark
// (`head.<view>`) names it.
type HeadView string

// The four views a head mark can name.
const (
	HeadFront HeadView = "front" // the face toward the viewer
	HeadBack  HeadView = "back"  // the back of the head toward the viewer
	HeadSide  HeadView = "side"  // in profile
	HeadCrown HeadView = "crown" // seen from above, face down
)

var headViews = []HeadView{HeadFront, HeadBack, HeadSide, HeadCrown}

type markAt struct {
	Mark
	line int
}

type block struct {
	header int
	rows   [][]uint16
	marks  []markAt
}

// atLine is what is wrong with the line counted n from 0.
func atLine(n int, kind error) error { return &LineError{Line: n + 1, Kind: kind} }

// ParseSprite decodes a `.sprite` file: one frame per `@frame N` block, each
// with the `@mark <name> <x> <y>` lines its block carries, its pixels drawn in
// p's keys. Timing is set afterwards with SetTiming.
func ParseSprite(src string, p *Palette) (*Sprite, error) {
	var (
		frames  []indexedFrame
		marks   [][]Mark
		current *block
	)
	finish := func() error {
		if current == nil {
			return nil
		}
		f, ms, err := current.finish()
		if err != nil {
			return err
		}
		frames = append(frames, f)
		marks = append(marks, ms)
		return nil
	}

	for n, raw := range strings.Split(src, "\n") {
		line := stripComment(raw)
		if line == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "@frame"); ok {
			if err := finish(); err != nil {
				return nil, err
			}
			if _, err := parseUint(strings.TrimSpace(rest), 32); err != nil {
				return nil, atLine(n, errFrameNumber)
			}
			current = &block{header: n}
			continue
		}
		if current == nil {
			return nil, atLine(n, errDataBefore)
		}
		if rest, ok := strings.CutPrefix(line, "@mark"); ok {
			if err := current.addMark(rest, n); err != nil {
				return nil, err
			}
			continue
		}
		row, err := parseRow(line, p)
		if err != nil {
			return nil, atLine(n, err)
		}
		if err := pushRow(current, row); err != nil {
			return nil, atLine(n, err)
		}
	}
	if err := finish(); err != nil {
		return nil, err
	}
	if len(frames) == 0 {
		return nil, ErrNoFrames
	}
	return newSprite(frames, marks, p), nil
}

// finish is the frame the block's rows make, and its marks.
func (b *block) finish() (indexedFrame, []Mark, error) {
	f, err := rowsToFrame(b.rows)
	if err != nil {
		return indexedFrame{}, nil, atLine(b.header, err)
	}
	var ms []Mark
	for _, m := range b.marks {
		if m.X >= f.w || m.Y >= f.h {
			return indexedFrame{}, nil, atLine(m.line,
				fmt.Errorf("@mark %s %d %d %w %dx%d frame", m.Name, m.X, m.Y, errMarkOutside, f.w, f.h))
		}
		ms = append(ms, m.Mark)
	}
	return f, ms, nil
}

// addMark adds the mark whose fields line n carries.
func (b *block) addMark(fields string, n int) error {
	m, err := parseMark(fields)
	if err != nil {
		return atLine(n, err)
	}
	for _, o := range b.marks {
		if o.Name == m.Name || (strings.HasPrefix(o.Name, headMark) && strings.HasPrefix(m.Name, headMark)) {
			return atLine(n, errDuplicateMark)
		}
	}
	b.marks = append(b.marks, markAt{m, n})
	return nil
}

// parseUint is Rust's from_str for unsigned integers: digits, with one
// optional leading '+'.
func parseUint(s string, bits int) (uint64, error) {
	s = strings.TrimPrefix(s, "+")
	if s == "" || s[0] == '+' {
		return 0, strconv.ErrSyntax
	}
	n, err := strconv.ParseUint(s, 10, bits)
	if err != nil {
		return 0, fmt.Errorf("not %d bits of digits: %w", bits, err)
	}
	return n, nil
}

func stripComment(line string) string {
	if i := strings.IndexByte(line, '#'); i >= 0 {
		line = line[:i]
	}
	return strings.TrimSpace(line)
}

// parseMark reads the fields of an `@mark <name> <x> <y>` line after its
// keyword. A head mark must name a view.
func parseMark(fields string) (Mark, error) {
	f := strings.Fields(fields)
	if len(f) != 3 {
		return Mark{}, errMarkFields
	}
	name := f[0]
	for _, c := range name {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '.' && c != '_' {
			return Mark{}, fmt.Errorf("@mark name %q %w", name, errMarkName)
		}
	}
	var xy [2]int
	for i, v := range f[1:] {
		n, err := parseUint(v, 16)
		if err != nil {
			return Mark{}, fmt.Errorf("@mark %q %w", v, errMarkCoordinate)
		}
		xy[i] = int(n) //nolint:gosec // parsed within 16 bits
	}
	if view, ok := strings.CutPrefix(name, headMark); ok && !slices.Contains(headViews, HeadView(view)) {
		quoted := make([]string, len(headViews))
		for i, v := range headViews {
			quoted[i] = strconv.Quote(string(v))
		}
		return Mark{}, fmt.Errorf("@mark %s %w: a head is %s<one of [%s]>", name, errHeadView, headMark, strings.Join(quoted, ", "))
	}
	return Mark{Name: name, X: xy[0], Y: xy[1]}, nil
}

func parseRow(line string, p *Palette) ([]uint16, error) {
	var out []uint16
	for tok := range strings.FieldsSeq(line) {
		runes := []rune(tok)
		if len(runes) != 1 {
			return nil, fmt.Errorf("%w (got %q)", errPixelToken, tok)
		}
		key := runes[0]
		i, ok := p.DrawableIndex(key)
		if !ok {
			return nil, fmt.Errorf("%w %q", errUnknownKey, key)
		}
		if i >= PaletteCapacity {
			return nil, fmt.Errorf("palette key %q %w", key, errKeyPast)
		}
		out = append(out, uint16(i)) //nolint:gosec // an index, below PaletteCapacity
	}
	return out, nil
}

// pushRow appends row to a frame's rows, rejected where it breaks the frame's
// shape, so the error names the row's own line.
func pushRow(b *block, row []uint16) error {
	if len(b.rows)+1 > maxDim {
		return fmt.Errorf("frame has %d %w", len(b.rows)+1, errTooManyRows)
	}
	if len(b.rows) == 0 {
		if len(row) > maxDim {
			return fmt.Errorf("frame row width %d %w", len(row), errTooWide)
		}
	} else if len(row) != len(b.rows[0]) {
		return fmt.Errorf("%w at row %d (expected %d, got %d)", errRagged, len(b.rows), len(b.rows[0]), len(row))
	}
	b.rows = append(b.rows, row)
	return nil
}

func rowsToFrame(rows [][]uint16) (indexedFrame, error) {
	if len(rows) == 0 {
		return indexedFrame{}, errNoRows
	}
	f := indexedFrame{w: len(rows[0]), h: len(rows)}
	for _, r := range rows {
		f.idx = append(f.idx, r...)
	}
	return f, nil
}
