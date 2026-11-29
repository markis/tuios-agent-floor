package tally

import (
	"strconv"

	"tuios-agent-floor/internal/agent"
)

// Today is what every reader shows of the day's count: its tokens, else its tool
// calls, else nothing, so nobody sees a 0. A nil count is none.
func Today(t *agent.Today) string {
	if t == nil {
		return ""
	}
	count, unit := t.Tokens, "token"
	if count == 0 {
		count, unit = t.ToolCalls, "tool call"
	}
	switch count {
	case 0:
		return ""
	case 1:
		return "1 " + unit
	}
	return Compact(count) + " " + unit + "s"
}

// Compact is n in its short form, 816, 9.5K or 2.4M: one decimal under 10 of the
// unit, none above, cut off rather than rounded.
func Compact(n uint64) string {
	const (
		k = 1_000
		m = 1_000_000
	)
	switch {
	case n >= m:
		return scaled(n, m, "M")
	case n >= k:
		return scaled(n, k, "K")
	}
	return strconv.FormatUint(n, 10)
}

// scaled is n in units of unit. Its tenth is taken only under ten of them, so no
// count overflows on its way.
func scaled(n, unit uint64, suffix string) string {
	whole := strconv.FormatUint(n/unit, 10)
	if n/unit >= 10 {
		return whole + suffix
	}
	return whole + "." + strconv.FormatUint(n%unit*10/unit, 10) + suffix
}
