// Package text is the writing a frame shows over its picture, which a terminal
// sets in its own font: the badges, the wall board's lines and the floor indicator
// as the scene hands them over, the one width rule every line is laid out by, and
// the cells of the half-block grid a line lands in. It ports the half-block part
// of the reference's display text.
package text

import (
	"iter"
	"strings"
	"unicode/utf8"

	"tuios-agent-floor/internal/agent"

	"github.com/clipperhouse/displaywidth"
)

// widths is the reference's measure, never east Asian: an ambiguous character
// takes one cell. It is tcell v3's own library and options with tcell's
// RUNEWIDTH_EASTASIAN switch off; with it on, tcell draws the half block itself
// two cells wide, so no office is drawn under it anyway.
var widths = displaywidth.Options{}

// soundMarks are U+FF9E and U+FF9F, the halfwidth (semi-)voiced sound marks: they
// extend the kana before them, but a terminal draws each in a cell of its own.
const soundMarks = "\uff9e\uff9f"

// Clusters yields each grapheme cluster of s that takes a cell, with the cells it
// takes, in order: a cluster as tcell's buffer measures and writes it, by its first
// character. A halfwidth sound mark is cut from the cluster it extends and yielded
// with what follows it there, so that tcell writes it in the cell a terminal draws
// it in, as the reference counts it. A Thai or Indic spacing mark (U+0E33 in
// U+0E01 U+0E33) is tcell's limit: a terminal draws its cluster in two cells, but
// tcell's buffer writes it in one, and Cells counts the one.
//
// A cluster of no width is left out, as is one holding a control or a bidi
// control (agent.IsTerminalUnsafe) or bytes that are not UTF-8: none of them ever
// reaches a cell. A terminal would glue a zero-width cluster onto the next, so
// leaving it out keeps each cluster in the cells counted for it.
func Clusters(s string) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		g := widths.StringGraphemes(s)
		for g.Next() {
			cluster := g.Value()
			if !utf8.ValidString(cluster) || strings.ContainsFunc(cluster, agent.IsTerminalUnsafe) {
				continue
			}
			if !strings.ContainsAny(cluster, soundMarks) {
				if n := g.Width(); n > 0 && !yield(cluster, n) {
					return
				}
				continue
			}
			for rest := cluster; rest != ""; {
				_, first := utf8.DecodeRuneInString(rest)
				piece := rest
				if i := strings.IndexAny(rest[first:], soundMarks); i >= 0 {
					piece = rest[:first+i]
				}
				rest = rest[len(piece):]
				if n := widths.String(piece); n > 0 && !yield(piece, n) {
					return
				}
			}
		}
	}
}

// Cells is the cells s takes, the one width every line of it is laid out by.
func Cells(s string) int {
	n := 0
	for _, cells := range Clusters(s) {
		n += cells
	}
	return n
}
