package figure

import (
	"math"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
)

// Ports of S/pose/pure/tests.rs.

func TestATypistKeysEveryFrameAndRestsOnTheFirst(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	typing := bundled(t).Piece(art.Typing)
	ms := uint64(typing.FrameMS())
	frame := func(at uint64) int { return typingFrame(now, clock.BeatAtMS(at), typing) }
	if frame(0) == frame(ms) {
		t.Error("it keys no frame")
	}
	if frame(0) != frame(ms*uint64(len(typing.Frames()))) {
		t.Error("its loop does not come round")
	}
	if got := typingFrame(now.Add(125*time.Millisecond), clock.Still.Beat(now), typing); got != 0 {
		t.Errorf("at rest a typist holds frame %d, want the first", got)
	}
}

// These two are this port's own.

// The loop is the art's own, however many frames it has and however long each
// holds: one of no time holds a millisecond.
func TestATypingLoopIsItsArts(t *testing.T) {
	loop := bundled(t).Piece(art.CatWalk)
	frames := uint64(len(loop.Frames()))
	if frames < 3 {
		t.Fatalf("%d frames", frames)
	}
	for _, hold := range []uint64{0, 1, 90, 125} {
		loop.SetTiming(int(hold), 0)
		for _, began := range []uint64{0, 1, 125, 250, 1_700_000_000_123} {
			for _, ms := range []uint64{0, 1, 90, 124, 125, 1000, 1_700_000_000_000} {
				each := max(hold, 1)
				want := int((ms/each + began/each) % frames)
				if got := typingFrame(time.UnixMilli(int64(began)), clock.BeatAtMS(ms), loop); got != want {
					t.Errorf("%d ms a frame, began at %d, at %d: frame %d, want %d", hold, began, ms, got, want)
				}
			}
		}
	}
}

// Two frames of 125 ms, phased by when the typing began: not by who types, when
// the beat began or what is written.
func TestATypistIsPhasedByWhenItBegan(t *testing.T) {
	s := officeOf(t)
	zero := time.Unix(0, 0)
	for _, began := range []time.Time{
		{},
		zero.Add(-5 * time.Second), zero, zero.Add(124_999_999), zero.Add(125_000_000), zero.Add(249_999_999),
		rigNow, rigNow.Add(125 * time.Millisecond), rigNow.Add(250 * time.Millisecond), rigNow.Add(time.Hour), time.Unix(1<<40, 0),
	} {
		phase := uint64(max(began.UnixMilli(), 0)) / 125 % 2
		for _, id := range []agent.ID{0, 1, 4321, math.MaxUint64} {
			typist := atDesk(id, 0, agent.RunningActivity(nil))
			typist.StateStartedAt = began
			in := inputOf(t, s, rigNow, clock.Full, typist)
			for _, ms := range []uint64{0, 124, 125, 249, 250, 374, 375, 1_700_000_000_000, 1_700_000_000_125} {
				if got, want := onlyOne(t, in.on(clock.BeatAtMS(ms))).Frame, int((ms/125%2+phase)%2); got != want {
					t.Errorf("began %v, at %d ms: frame %d, want %d", began, ms, got, want)
				}
			}
			for n := range 12 {
				now := rigNow.Add(time.Duration(n) * 125 * time.Millisecond)
				// a quarter of the pace
				slow := uint64(now.UnixMilli()) / 500
				if got, want := onlyOne(t, inputOf(t, s, now, clock.Calm, typist)).Frame, int((slow%2+phase)%2); got != want {
					t.Errorf("calm, began %v, at %v: frame %d, want %d", began, now, got, want)
				}
				if got := onlyOne(t, inputOf(t, s, now, clock.Still, typist)).Frame; got != 0 {
					t.Errorf("still, began %v, at %v: frame %d", began, now, got)
				}
			}
		}
	}
}

// Port of S/pixel_painter/tests.rs.

// A typist keys on the art its seat resolves to: a back-turned desk plays
// typing_back's own loop, which a pack may time apart from typing's.
func TestATypistKeysOnTheArtItsSeatResolvesTo(t *testing.T) {
	s := officeOf(t)
	for _, c := range []struct {
		facing art.Facing
		piece  art.Piece
		ms     uint64
	}{{art.North, art.TypingBack, 250}, {art.South, art.Typing, 375}} {
		typist := atDesk(idOf("/p/sim-seam.jsonl"), facingDesk(t, s, c.facing), agent.RunningActivity(nil))
		in := inputOf(t, s, rigNow, clock.Full, typist)
		in.Pack = bundled(t)
		in.Pack.Piece(c.piece).SetTiming(int(c.ms), 0)
		phase := uint64(typist.StateStartedAt.UnixMilli()) / c.ms
		for step := range 12 {
			at := in.at(rigNow.Add(time.Duration(step) * 125 * time.Millisecond))
			p := onlyOne(t, at)
			if want := int((at.Beat.MS()/c.ms + phase) % 2); p.Piece != c.piece || p.Frame != want {
				t.Errorf("facing %d, %d steps on: frame %d of %s, want %d", c.facing, step, p.Frame, p.Piece.Name(), want)
			}
		}
	}
}
