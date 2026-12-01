package scene

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The layout "office" is today's office drawn as files, and the office with no
// layout chosen. Floor 0 of it is exact at the three reference panes, so the
// reference images, which draw floor 0, hold over it as they did over today's
// office (layout.Compute), and it is drawn there as today's office was, pixel
// for pixel.

// renderedOffice is r drawn under the layout "office" at the size of its image.
func renderedOffice(t *testing.T, e *Engine, r reference) (Frame, *Input, *pix.Buffer) {
	t.Helper()
	want, err := refimg.Load(refimg.Path(r.name + ".png"))
	if err != nil {
		t.Fatal(err)
	}
	in := r.input(want.W(), want.H())
	in.Layout = "office"
	f, ok := e.Render(in)
	if !ok {
		t.Fatalf("%s: %dx%d too small for the office", r.name, want.W(), want.H())
	}
	return f, in, want
}

func TestTheReferenceImagesHoldOverTheOfficeFiles(t *testing.T) {
	e := testEngine(t)
	for _, r := range references {
		t.Run(r.name, func(t *testing.T) {
			f, in, want := renderedOffice(t, e, r)
			mask := append(referenceMask(t, e, in), signLightMask(f.Layout)...)
			rep := refimg.Compare(f.Pixels, want, mask, 0)
			if rep.Share() != 1 {
				t.Errorf("share %.6f (%d of %d); worst %v", rep.Share(), rep.Within, rep.Compared, rep.Worst)
			}
			today, ok := layout.Compute(worldtest.Office().Pack, in.Viewport, nil, layout.FloorSeed(in.Floor))
			if !ok {
				t.Fatalf("premise: today's office lays out at %v", in.Viewport.Size)
			}
			if diffs := layout.Differences(today, f.Layout); diffs != nil {
				t.Errorf("the office's scene differs from today's in %d ways, the first %s", len(diffs), diffs[0].Part)
			}
			drawn, ok := engineShowing(t, in.Viewport, today).Render(r.input(want.W(), want.H()))
			if !ok || drawn.Layout != today {
				t.Fatal("the engine does not draw today's office it was given")
			}
			if !slices.Equal(drawn.Pixels.Pix(), f.Pixels.Pix()) {
				t.Error("the office is not drawn as today's office was, pixel for pixel")
			}
		})
	}
}

// liveOfficeMinutes is how long the lived-in test of the office files lives:
// ten simulated minutes, three under -short.
func liveOfficeMinutes() int {
	if testing.Short() {
		return 3
	}
	return 10
}

// The office files are lived in, floors 0 to 4 at the three reference panes:
// every agent seated, a stop rested at, no figure off the canvas, no panic.
// Each floor-pane is lived in twice: with no layout chosen, as the program
// shows it, and under the name office, which chooses the same files.
func TestAnOfficeIsLivedInOverTheFiles(t *testing.T) {
	panes := []layout.Viewport{layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148)}
	for _, name := range []string{"", "office"} {
		for floor := range 5 {
			for _, v := range panes {
				run := liveLayout(t, name, floor, v, liveOfficeMinutes())
				t.Logf("layout %q floor %d %v: %d seated, %d stops rested at, %d bubbles",
					name, floor, v, len(run.seated), len(run.rested), len(run.chats))
			}
		}
	}
}
