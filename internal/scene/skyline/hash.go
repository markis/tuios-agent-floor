package skyline

const (
	// goldenGamma32 is the high half of ⌊2⁶⁴/φ⌋ (lib.rs:122).
	goldenGamma32 uint32 = 0x9e37_79b9
	// murmur3FMix32M1 is murmur3's first finalizer multiplier (lib.rs:124).
	murmur3FMix32M1 uint32 = 0x85eb_ca6b
)

// hash32 is the city's deterministic hash: the same office always gets the same
// skyline and the same lit windows (skyline.rs:595).
func hash32(n uint32) uint32 {
	v := n * goldenGamma32
	v ^= v >> 15
	v *= murmur3FMix32M1
	return v ^ (v >> 13)
}

// pickIn is a value from r[0] to r[1], both in, chosen by n (skyline.rs:588).
func pickIn(r [2]int, n uint32) int {
	span := uint64(r[1]-r[0]) + 1             //nolint:gosec // every range is ascending
	return r[0] + int(uint64(hash32(n))%span) //nolint:gosec // below span, an int
}
