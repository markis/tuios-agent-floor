// Package rng holds the scene's deterministic hashing: splitmix64's finalizer,
// the seeded draw and stream built on it, and an unbiased spread over a range.
// Every draw is a pure function of its seed, so a frame is too.
package rng

// GoldenGamma is floor(2^64/phi), phi the golden ratio: the Fibonacci-hashing
// multiplier and splitmix64's increment.
const GoldenGamma uint64 = 0x9e3779b97f4a7c15

// SplitMix64 is the splitmix64 finalizer.
func SplitMix64(z uint64) uint64 {
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// Draw is draw n of the splitmix64 stream seeded at seed, counting from 1: draw
// 0 is the bare finalizer, which maps 0 to 0.
func Draw(seed, n uint64) uint64 {
	return SplitMix64(seed + n*GoldenGamma)
}

// mantissaBits is a float32's significand width.
const mantissaBits = 24

// Stream is a deterministic run of Draw's draws, counting from 1.
type Stream struct {
	seed, n uint64
}

// NewStream is the stream seeded at seed.
func NewStream(seed uint64) *Stream { return &Stream{seed: seed} }

// Draw is the stream's next raw draw.
func (s *Stream) Draw() uint64 {
	s.n++
	return Draw(s.seed, s.n)
}

// U is the stream's next draw in [0, 1), at a float32's full precision.
func (s *Stream) U() float32 {
	return float32(s.Draw()>>(64-mantissaBits)) / float32(uint64(1)<<mantissaBits)
}

// Between is the stream's next draw in [a, b).
func (s *Stream) Between(a, b float32) float32 {
	return a + (b-a)*s.U()
}

// Spread is hash spread over [0, length) alike on every platform. An empty
// range spreads to 0.
func Spread(hash uint64, length int) int {
	if length <= 0 {
		return 0
	}
	return int(hash % uint64(length)) //nolint:gosec // below length, an int
}
