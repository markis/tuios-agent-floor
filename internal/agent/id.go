// Package agent holds what the office knows about running agent sessions: ids,
// the scene state, and desk seating.
//
// Optional values follow one convention through the package. An optional
// struct or time is a pointer (*time.Time, *ToolUse). Optional
// text is *string, because the reference keeps None and Some("") apart (a wire
// that names an empty tool id is not one that names none). The empty string
// stands for "absent" only where the reference itself has a plain String that
// may be blank: nowhere in these types. Required text and times are values.
//
// The package imports neither internal/scene nor internal/tui, never calls
// time.Now, and never reads the terminal: every time arrives as an argument.
package agent

import "fmt"

// ID is an opaque, source-namespaced session identifier: a 64-bit FNV-1a hash
// of (source, opaque id), so two sources never collide on the same opaque id.
type ID uint64

const (
	fnvOffsetBasis uint64 = 0xcbf29ce484222325
	fnvPrime       uint64 = 0x100000001b3
)

// FromParts hashes source, a 0xff domain separator (so ("a","bc") cannot
// collide with ("ab","c")) and opaque, as FNV-1a 64 over the bytes.
func FromParts(source, opaque string) ID {
	h := fnvOffsetBasis
	fold := func(b byte) { h = (h ^ uint64(b)) * fnvPrime }
	for i := range len(source) {
		fold(source[i])
	}
	fold(0xff)
	for i := range len(opaque) {
		fold(opaque[i])
	}
	return ID(h)
}

// String renders the id as 16 lowercase hex digits.
func (id ID) String() string { return fmt.Sprintf("%016x", uint64(id)) }
