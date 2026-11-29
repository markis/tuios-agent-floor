package layout_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// layouttest.Digest is layout's own digest, written again from what layout
// exports so the tests of other packages can pin an office: the two agree on
// today's offices, on built ones and on an empty scene.
func TestLayouttestsDigestIsLayoutsOwn(t *testing.T) {
	var scenes []*layout.Scene
	for _, v := range []layout.Viewport{
		layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148), layout.Full(300, 200),
		layout.Full(layout.MinSize(worldtest.Office().Pack).W, layout.MinSize(worldtest.Office().Pack).H),
		{Size: layout.Size{W: 226, H: 150}, Insets: layout.Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}},
	} {
		for floor := range 10 {
			if s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor)); ok {
				scenes = append(scenes, s)
			}
		}
	}
	built := 0
	for seed := uint64(0); built < 20 && seed < 200; seed++ {
		if s, err := layout.Build(layouttest.RandomFloor(seed)); err == nil {
			scenes = append(scenes, s)
			built++
		}
	}
	if built == 0 {
		t.Fatal("no random floor built: the copy is held to no built office")
	}
	scenes = append(scenes, (&layout.Scene{}).WithPack(worldtest.Office().Pack))
	for i, s := range scenes {
		if got, want := layouttest.Digest(s), layout.Digest(s); got != want {
			t.Errorf("scene %d (%dx%d): layouttest.Digest differs from layout's digest:\n%s", i, s.BufW, s.BufH, firstDifferentLine(got, want))
		}
	}
}

// firstDifferentLine is the first line where got and want part.
func firstDifferentLine(got, want string) string {
	for i := 0; i < len(got) && i < len(want); i++ {
		if got[i] != want[i] {
			start := i
			for start > 0 && got[start-1] != '\n' {
				start--
			}
			end := func(s string) string {
				for j := i; j < len(s); j++ {
					if s[j] == '\n' {
						return s[start:j]
					}
				}
				return s[start:]
			}
			return " got  " + end(got) + "\n want " + end(want)
		}
	}
	return "one is a prefix of the other"
}
