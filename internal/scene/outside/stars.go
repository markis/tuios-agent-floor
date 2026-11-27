package outside

import (
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/rng"
)

const (
	// starSparsity is one cell in this many holding a star (celestial.rs:150).
	starSparsity = 47
	// starAlphaMax is a star's blend toward white at full strength
	// (celestial.rs:209).
	starAlphaMax float32 = 0.55
	// starCycleBaseBeats and starCycleSpanBeats bound a star's twinkle cycle in
	// beats: base to base+span-1 (celestial.rs:212-213).
	starCycleBaseBeats = 16
	starCycleSpanBeats = 24
	// murmur64aM is crate::MURMUR64A_M (lib.rs:123); splitmix64M2 is
	// SPLITMIX64_M2.
	murmur64aM   uint64 = 0xc6a4a7935bd1e995
	splitmix64M2 uint64 = 0x94d049bb133111eb
)

// starColor is a star's hue (celestial.rs:203).
var starColor = pix.RGB{R: 255, G: 255, B: 255}

// starExists is whether the absolute cell (x, y) holds a star (celestial.rs:217).
func starExists(x, y int) bool {
	h := uint64(x) * rng.GoldenGamma //nolint:gosec // a cell is never negative
	h ^= uint64(y) * murmur64aM      //nolint:gosec // a cell is never negative
	h = (h ^ h>>17) * splitmix64M2
	return h%starSparsity == 0
}

// starSeed is the star's own seed (celestial.rs:225).
func starSeed(x, y int) uint64 {
	return uint64(x)*131 ^ uint64(y)*521 //nolint:gosec // a cell is never negative
}

// starTwinkleCycleMS is the star's cycle in ms, a whole number of beats
// (celestial.rs:229).
func starTwinkleCycleMS(seed uint64) uint64 {
	return (starCycleBaseBeats + seed%starCycleSpanBeats) * clock.FullTickMS
}

// starTwinkle is whether the star at (x, y) shines on the beat b: seven phases
// in ten (celestial.rs:236).
func starTwinkle(x, y int, b clock.Beat) bool {
	seed := starSeed(x, y)
	phase := b.MS() / starTwinkleCycleMS(seed)
	return (seed+phase)*rng.GoldenGamma%10 < 7
}
