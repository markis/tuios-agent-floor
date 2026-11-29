package outside

import (
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/world"
)

// The stars' hash: murmur64aM is crate::MURMUR64A_M (lib.rs:123) and
// splitmix64M2 is SPLITMIX64_M2.
const (
	murmur64aM   uint64 = 0xc6a4a7935bd1e995
	splitmix64M2 uint64 = 0x94d049bb133111eb
)

// starExists is whether the absolute cell (x, y) holds a star: one cell in the
// view's StarSparsity (celestial.rs:217).
func starExists(v *world.Sky, x, y int) bool {
	h := uint64(x) * rng.GoldenGamma //nolint:gosec // a cell is never negative
	h ^= uint64(y) * murmur64aM      //nolint:gosec // a cell is never negative
	h = (h ^ h>>17) * splitmix64M2
	return h%uint64(v.StarSparsity) == 0 //nolint:gosec // a theme's sparsity is from 1 to 1024
}

// starSeed is the star's own seed (celestial.rs:225).
func starSeed(x, y int) uint64 {
	return uint64(x)*131 ^ uint64(y)*521 //nolint:gosec // a cell is never negative
}

// starTwinkleCycleMS is the star's cycle in ms, a whole number of beats: the
// view's StarCycleBaseBeats, and up to StarCycleSpanBeats-1 more
// (celestial.rs:229).
func starTwinkleCycleMS(v *world.Sky, seed uint64) uint64 {
	base, span := uint64(v.StarCycleBaseBeats), uint64(v.StarCycleSpanBeats) //nolint:gosec // a theme's beats are from 0 to 1024
	return (base + seed%span) * clock.FullTickMS
}

// starTwinkle is whether the star at (x, y) shines on the beat b: the view's
// StarTwinkleShown phases in its StarTwinklePhases (celestial.rs:236).
func starTwinkle(v *world.Sky, x, y int, b clock.Beat) bool {
	seed := starSeed(x, y)
	phase := b.MS() / starTwinkleCycleMS(v, seed)
	shown, phases := uint64(v.StarTwinkleShown), uint64(v.StarTwinklePhases) //nolint:gosec // a theme's phases are from 0 to 1024
	return (seed+phase)*rng.GoldenGamma%phases < shown
}
