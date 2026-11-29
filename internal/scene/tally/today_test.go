package tally

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"testing"

	"tuios-agent-floor/internal/agent"
)

func TestTheHeadlineIsTheTokensElseTheCallsElseNothing(t *testing.T) {
	for _, tc := range []struct {
		tokens, calls uint64
		want          string
	}{
		{1_200_000, 38, "1.2M tokens"},
		{0, 38, "38 tool calls"},
		{0, 0, ""},
		{1, 38, "1 token"},
		{0, 1, "1 tool call"},
		{0, 1_500, "1.5K tool calls"},
		{2, 0, "2 tokens"},
		{math.MaxUint64, 0, "18446744073709M tokens"},
	} {
		if got := Today(&agent.Today{Tokens: tc.tokens, ToolCalls: tc.calls}); got != tc.want {
			t.Errorf("%d tokens, %d calls: %q, want %q", tc.tokens, tc.calls, got, tc.want)
		}
	}
	if got := Today(nil); got != "" {
		t.Errorf("a day with no count: %q, want none", got)
	}
}

func TestCompactTokensReadsLikeTheDossier(t *testing.T) {
	for _, tc := range []struct {
		n    uint64
		want string
	}{
		{0, "0"},
		{816, "816"},
		{9_500, "9.5K"},
		{56_500, "56K"},
		{999_999, "999K"},
		{2_400_000, "2.4M"},
		{80_130_000, "80M"},
		// A hostile transcript's count saturates: it must render, not overflow.
		{math.MaxUint64, "18446744073709M"},
		// The edges of each form: the cut is toward zero.
		{999, "999"},
		{1_000, "1.0K"},
		{1_099, "1.0K"},
		{1_100, "1.1K"},
		{9_999, "9.9K"},
		{10_000, "10K"},
		{10_999, "10K"},
		{1_000_000, "1.0M"},
		{9_999_999, "9.9M"},
		{10_000_000, "10M"},
		{999_999_999_999, "999999M"},
	} {
		if got := Compact(tc.n); got != tc.want {
			t.Errorf("%d: %q, want %q", tc.n, got, tc.want)
		}
	}
}

// The reference takes tenths in 128 bits; the same arithmetic in big.Int agrees
// at every power of ten and its neighbors, and near the top of the range.
func TestCompactIsTheReferencesArithmetic(t *testing.T) {
	tenthsOf := func(n, unit uint64) uint64 {
		t := new(big.Int).Mul(new(big.Int).SetUint64(n), big.NewInt(10))
		return t.Div(t, new(big.Int).SetUint64(unit)).Uint64()
	}
	want := func(n uint64) string {
		unit, suffix := uint64(1_000), "K"
		switch {
		case n < 1_000:
			return strconv.FormatUint(n, 10)
		case n >= 1_000_000:
			unit, suffix = 1_000_000, "M"
		}
		tenths := tenthsOf(n, unit)
		if tenths >= 100 {
			return fmt.Sprintf("%d%s", tenths/10, suffix)
		}
		return fmt.Sprintf("%d.%d%s", tenths/10, tenths%10, suffix)
	}
	var probes []uint64
	for p := uint64(1); p <= math.MaxUint64/10; p *= 10 {
		for lead := uint64(1); lead < 10; lead++ {
			for d := range uint64(3) {
				probes = append(probes, lead*p-1+d, lead*p+p/10-1+d)
			}
		}
	}
	for d := range uint64(1000) {
		probes = append(probes, math.MaxUint64-d*1_844_674_407)
	}
	for _, n := range probes {
		if got := Compact(n); got != want(n) {
			t.Fatalf("%d: %q, want %q", n, got, want(n))
		}
	}
}
