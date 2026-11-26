package text

import (
	"fmt"
	"iter"
	"unicode/utf8"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/rng"
)

// Suffix is what tells an agent from its namesakes: 16 bits of its id, the low
// ones of its splitmix64 finalizer. It reads as its four hex digits.
type Suffix uint16

// SuffixOf is id's suffix.
func SuffixOf(id agent.ID) Suffix { return Suffix(rng.SplitMix64(uint64(id)) & 0xffff) }

func (s Suffix) String() string { return fmt.Sprintf("%04x", uint16(s)) }

// Tail is s as a name carries it: agent.LabelSep, then its digits.
func (s Suffix) Tail() string { return string(agent.LabelSep) + s.String() }

// Nameplate is an agent's name in its two parts, so that a cut tells its suffix
// from a separator of the label's own; only a count of its namesakes gives it one.
// It reads as the whole name.
type Nameplate struct {
	label  string
	suffix Suffix
	shared bool
}

// Suffix is n's suffix; false where no namesake shares its label.
func (n Nameplate) Suffix() (Suffix, bool) { return n.suffix, n.shared }

func (n Nameplate) String() string {
	if !n.shared {
		return n.label
	}
	return n.label + n.suffix.Tail()
}

// Fit is n in cells cells, and no more chars. A suffix is kept by cutting the
// label, as a suffix cut short tells nothing; a name with none is cut from its
// end. Neither is ever marked as cut.
func (n Nameplate) Fit(cells int) string {
	if !n.shared {
		return takeSpan(n.label, cells)
	}
	whole := n.String()
	if span(whole) <= cells {
		return whole
	}
	tail := n.suffix.Tail()
	if tailSpan := span(tail); tailSpan < cells {
		return takeSpan(n.label, cells-tailSpan) + tail
	}
	return takeSpan(whole, cells)
}

// span is what s spends of a cell budget: its cells, or its chars where a run of
// zero-width marks has more.
func span(s string) int { return max(Cells(s), utf8.RuneCountInString(s)) }

// takeSpan is the longest start of s whose span fits budget, its grapheme clusters
// whole.
func takeSpan(s string, budget int) string {
	end := 0
	g := widths.StringGraphemes(s)
	for g.Next() {
		next := end + len(g.Value())
		if span(s[:next]) > budget {
			break
		}
		end = next
	}
	return s[:end]
}

// Namesakes are the labels a set of agents wear, counted, so that each agent's
// Nameplate tells it from its namesakes.
type Namesakes map[string]int

// NamesakesOf counts the labels of agents: those a frame draws together, as its
// badges count them, the ones it does not draw included.
func NamesakesOf(agents iter.Seq[*agent.Slot]) Namesakes {
	n := Namesakes{}
	for s := range agents {
		n[s.Label.Text]++
	}
	return n
}

// Nameplate is s's name: its label, and its suffix where another counted agent
// wears that label.
func (n Namesakes) Nameplate(s *agent.Slot) Nameplate {
	p := Nameplate{label: s.Label.Text}
	if n[s.Label.Text] > 1 {
		p.suffix, p.shared = SuffixOf(s.ID), true
	}
	return p
}
