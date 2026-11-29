// Package physics is the kinematics of a walk: how long a leg takes, how far
// along it a walker is at a given time, and the octile geometry that measures
// the leg. It ports the reference's physics module.
//
// The kinematics are float32 throughout and bit-for-bit with the reference:
// every product that feeds an add or subtract sits in its own float32(...), so
// no architecture fuses it into an FMA, and a float is never converted to an
// integer before NaN and out-of-range values are ruled out.
package physics

import (
	"math"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/rng"
)

// Intent is why a walker walks; it picks the cruise speed and acceleration
// (physics.rs:11-22 WalkIntent).
type Intent int

// The intents, in the reference's order.
const (
	Entry Intent = iota
	Exit
	WanderOut
	WanderBack
	SnapBack
)

// The walk constants, in octile/ms and octile/ms^2.
const (
	// VCruiseCommute is the base cruise of Entry and Exit (physics.rs:26).
	VCruiseCommute float32 = 0.36
	// VCruiseWander is the base cruise of WanderOut and WanderBack (physics.rs:29).
	VCruiseWander float32 = 0.25
	// VCruiseSnapBack is the base cruise of SnapBack (physics.rs:33).
	VCruiseSnapBack float32 = 0.65
	// WalkAccel is the acceleration of every intent but SnapBack (physics.rs:36).
	WalkAccel float32 = 6.5e-4
	// WalkAccelSnapBack is SnapBack's acceleration (physics.rs:40).
	WalkAccelSnapBack float32 = 2.0e-3
	// SpeedMultMin is the slowest per-agent speed multiplier (physics.rs:43).
	SpeedMultMin float32 = 0.85
	// SpeedMultMax is the fastest per-agent speed multiplier (physics.rs:45).
	SpeedMultMax float32 = 1.20
)

// The arrival settle, in ms.
const (
	// PauseMSMin is the shortest arrival settle (physics.rs:48).
	PauseMSMin uint64 = 200
	// PauseMSMax is the longest arrival settle (physics.rs:50).
	PauseMSMax uint64 = 400
)

// Profile is the frozen kinematics of one walk leg, computed once at its start
// (physics.rs:54-66 WalkProfile). The zero Profile is the reference's INSTANT
// (physics.rs:70-76): a leg that takes no time.
type Profile struct {
	// DurationMS is accel, cruise and decel in total, without the arrival pause.
	DurationMS uint64
	// PauseMS is the per-agent settle on arrival.
	PauseMS uint64
	// PathLenOctile is the leg's length in octile units.
	PathLenOctile uint32
	// VCruise is the cruise speed with the agent's multiplier applied.
	VCruise float32
	// Accel is the leg's acceleration, kept so WalkProgress replays the same
	// kinematics.
	Accel float32
}

// IsInstant reports whether p is the zero Profile.
func (p Profile) IsInstant() bool { return p == Profile{} }

// Gait is how a walker moves: cruise speed, acceleration and settle on arrival
// (physics.rs:186-190).
type Gait struct {
	Cruise, Accel float32
	PauseMS       uint64
}

// SpeedMult is the agent's speed multiplier in [SpeedMultMin, SpeedMultMax]
// (physics.rs:83-90): bits 24..34 of the finalized id.
func SpeedMult(id agent.ID) float32 {
	z := rng.SplitMix64(uint64(id))
	bits := (z >> 24) & 0x3FF
	t := float32(bits) / 1023.0
	lo, hi := SpeedMultMin, SpeedMultMax
	return lo + float32(t*float32(hi-lo))
}

// PauseMSFor is the agent's arrival settle in [PauseMSMin, PauseMSMax]
// (physics.rs:96-103): bits 40..52 of the finalized id, in float64.
func PauseMSFor(id agent.ID) uint64 {
	z := rng.SplitMix64(uint64(id))
	bits := (z >> 40) & 0xFFF
	t := float64(bits) / 4095.0
	return PauseMSMin + uint64(t*float64(PauseMSMax-PauseMSMin))
}

// kinematics is the regime a leg resolves to (physics.rs:115-141
// WalkKinematics) with its phase boundaries, in ms.
type kinematics struct {
	triangular bool
	tHalf      float32 // triangular
	tA, tC     float32 // trapezoidal
}

// resolveKinematics is physics.rs:122-135: L_crit = v*v/a is the length below
// which the leg never reaches cruise.
func resolveKinematics(l, v, a float32) kinematics {
	lCrit := float32(v*v) / a
	if l < lCrit {
		return kinematics{triangular: true, tHalf: float32(math.Sqrt(float64(l / a)))}
	}
	return kinematics{tA: v / a, tC: (l - lCrit) / v}
}

// total is the leg's duration in ms (physics.rs:137-141).
func (k kinematics) total() float32 {
	if k.triangular {
		return 2 * k.tHalf
	}
	return float32(2*k.tA) + k.tC
}

// u64FromFloat is Rust's saturating f32 as u64: NaN and negatives are 0.
func u64FromFloat(x float32) uint64 {
	switch {
	case x != x || x <= 0:
		return 0
	case float64(x) >= math.MaxUint64:
		return math.MaxUint64
	}
	return uint64(x)
}

// WalkProfile freezes a leg of lenOctile octile units for intent, with the
// agent's speed and pause (physics.rs:156-178).
func WalkProfile(lenOctile uint32, intent Intent, id agent.ID) Profile {
	vBase := VCruiseCommute
	switch intent {
	case Entry, Exit:
	case SnapBack:
		vBase = VCruiseSnapBack
	case WanderOut, WanderBack:
		vBase = VCruiseWander
	}
	accel := WalkAccel
	if intent == SnapBack {
		accel = WalkAccelSnapBack
	}
	return WalkProfileFor(lenOctile, Gait{
		Cruise:  float32(vBase * SpeedMult(id)),
		Accel:   accel,
		PauseMS: PauseMSFor(id),
	})
}

// WalkProfileFor freezes a leg of lenOctile octile units at gait: its duration
// is 0 for an empty leg, else the total rounded half away from zero
// (physics.rs:181-202).
func WalkProfileFor(lenOctile uint32, g Gait) Profile {
	var duration uint64
	if lenOctile != 0 {
		total := resolveKinematics(float32(lenOctile), g.Cruise, g.Accel).total()
		duration = u64FromFloat(float32(math.Round(float64(total))))
	}
	return Profile{
		DurationMS:    duration,
		PauseMS:       g.PauseMS,
		PathLenOctile: lenOctile,
		VCruise:       g.Cruise,
		Accel:         g.Accel,
	}
}

// WalkProgress is how far along its leg a walker is elapsedMS in: the nearest
// LegProgress to s(elapsed)/L (physics.rs:529-565). A leg of zero length, or
// one past its duration (the pause included), is LegDone.
func WalkProgress(p *Profile, elapsedMS uint64) LegProgress {
	if p.PathLenOctile == 0 || elapsedMS >= p.DurationMS {
		return LegDone
	}
	l := float32(p.PathLenOctile)
	v, a := p.VCruise, p.Accel
	t := float32(elapsedMS)
	// accel is 0.5*a*t*t as the reference evaluates it: ((0.5*a)*t)*t.
	accel := func(t float32) float32 { return float32(float32(0.5*a)*t) * t }
	var s float32
	k := resolveKinematics(l, v, a)
	switch {
	case k.triangular:
		if t <= k.tHalf {
			s = accel(t)
		} else {
			dt := float32(2*k.tHalf) - t
			s = l - accel(dt)
		}
	default:
		cruiseEnd := k.tA + k.tC
		total := float32(2*k.tA) + k.tC
		switch {
		case t <= k.tA:
			s = accel(t)
		case t <= cruiseEnd:
			dA := accel(k.tA)
			s = dA + float32(v*(t-k.tA))
		default:
			dt := total - t
			s = l - accel(dt)
		}
	}
	return LegNearest(s, l)
}

// WalkArrived reports whether the walk and its arrival pause have both elapsed
// (physics.rs:569-571).
func WalkArrived(p *Profile, elapsedMS uint64) bool {
	return elapsedMS >= p.DurationMS+p.PauseMS
}
