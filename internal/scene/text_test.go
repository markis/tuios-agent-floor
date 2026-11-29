package scene

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/text"
)

// wearing is s wearing label.
func wearing(s *agent.Slot, label string) *agent.Slot {
	s.Label = agent.Label{Text: label}
	return s
}

func render(t *testing.T, in *Input) Frame {
	t.Helper()
	f, ok := testEngine(t).Render(in)
	if !ok {
		t.Fatal("too small")
	}
	return f
}

// lineOf is what a terminal writes of r: its spans, padded a cell each side on a
// plate.
func lineOf(r *text.Run) string {
	var b strings.Builder
	for _, sp := range r.Spans {
		b.WriteString(sp.Glyphs())
	}
	if r.Plate != nil {
		return " " + b.String() + " "
	}
	return b.String()
}

// sameRuns reports whether a and b are the same lines.
func sameRuns(a, b []text.Run) bool {
	return slices.EqualFunc(a, b, func(x, y text.Run) bool { return x.Equal(&y) })
}

// A classic frame hands over its badges and its signs apart, and a refused frame
// leaves them empty.
func TestAClassicFrameHandsOverItsBadgesAndSignsApart(t *testing.T) {
	in := live(0, nightfall, peopled(wearing(seated("a", 0, editing()), "cc·api"), wearing(seated("b", 3, agent.IdleActivity()), "cc·web")))
	f := render(t, in)
	if len(f.Text.Badges) != 2 {
		t.Errorf("the office badges %d agents, want 2", len(f.Text.Badges))
	}
	if f.Text.Within != f.Layout.TextArea() {
		t.Errorf("the text keeps to %+v, not the text area %+v", f.Text.Within, f.Layout.TextArea())
	}
	place := text.Place{Index: 0, Floors: 1}
	board := text.WallBoard(floorOnly(in.Agents, 0), place, in.Timing, f.Layout.Room().NeonPanelInnerW())
	if want := text.Signs(&board, f.Layout, place, in.Theme); !sameRuns(f.Text.Signs, want) {
		t.Errorf("the signs are %+v, want the board's then the indicator: %+v", f.Text.Signs, want)
	}
	for _, r := range f.Text.Signs {
		if strings.Contains(lineOf(&r), "cc·") {
			t.Errorf("a badge among the signs: %q", lineOf(&r))
		}
	}
	refused := *in
	refused.Viewport = layout.Full(1, 1)
	if g, ok := testEngine(t).Render(&refused); ok || g.Text.Badges != nil || g.Text.Signs != nil || g.Text.Within != (layout.Bounds{}) {
		t.Errorf("a refused frame hands over %+v", g.Text)
	}
}

// A badge hangs over each figure drawn, at its label anchor, in the order they
// were drawn, the last on top; one figure, one badge.
func TestABadgeHangsOverEachDrawnFigureInPaintOrder(t *testing.T) {
	in := referenceNamed(t, "agents-day").input(168, 116)
	in.Agents = refimg.SampleScene(in.Timing.Now, 16, 16)
	f := render(t, in)
	if len(f.Text.Badges) != len(f.Placements) || len(f.Placements) != 16 {
		t.Fatalf("%d badges for %d figures", len(f.Text.Badges), len(f.Placements))
	}
	for i, b := range f.Text.Badges {
		p := f.Placements[i]
		if b.Agent != p.ID || b.At != p.LabelAnchor {
			t.Errorf("badge %d is %v at %v, its figure %v at %v", i, b.Agent, b.At, p.ID, p.LabelAnchor)
		}
		sl := in.Agents.Agents[p.ID]
		if b.Plate != in.Theme.UI.TooltipBg || b.Marker != in.Theme.Source.ClaudeCode || b.Name.Ink != text.InkOf(sl, in.Theme).Name {
			t.Errorf("badge %d is inked %+v", i, b)
		}
	}
}

// Every seated badge hangs at its figure's label anchor: over its frame's top, and
// over a raised monitor where one rises over the sitter's head.
func TestEverySeatedBadgeTopsItsFrameAndClearsARaisedMonitor(t *testing.T) {
	e := testEngine(t)
	in := live(0, nightfall.Add(9*time.Second), nil)
	s, ok := e.layoutFor("", in.Viewport, 0)
	if !ok {
		t.Fatal("too small")
	}
	slots := make([]*agent.Slot, 0, len(s.HomeDesks))
	for i := range s.HomeDesks {
		slots = append(slots, seated(string(rune('a'+i)), i, agent.RequiresActionActivity(new("perm"))))
	}
	in.Agents = peopled(slots...)
	f, _ := e.Render(in)
	if len(f.Text.Badges) != len(s.HomeDesks) {
		t.Fatalf("%d badges for %d desks", len(f.Text.Badges), len(s.HomeDesks))
	}
	raised := false
	for i, b := range f.Text.Badges {
		p := f.Placements[i]
		frame := e.pack.Piece(p.Piece).FrameAt(p.Frame)
		if b.At != p.LabelAnchor || b.At.X != p.TopLeft.X+frame.W()/2 || b.At.Y > p.TopLeft.Y+1 {
			t.Errorf("desk %d: the badge hangs at %v, its frame at %v", p.Desk, b.At, p.TopLeft)
		}
		raised = raised || b.At.Y < p.TopLeft.Y
	}
	if !raised {
		t.Error("premise: some back-turned sitter's monitor rises over their head")
	}
}

// The breath bobs the sprite, not its badge.
func TestABreathingSittersBadgeHoldsStill(t *testing.T) {
	e := testEngine(t)
	agents := peopled(wearing(seated("sitter", 2, agent.IdleActivity()), "cc·api"))
	tops, badges := map[int]bool{}, map[layout.Point]bool{}
	for step := range 24 {
		f, _ := e.Render(live(0, nightfall.Add(time.Duration(step)*250*time.Millisecond), agents))
		if len(f.Placements) != 1 || len(f.Text.Badges) != 1 {
			t.Fatalf("%d figures, %d badges", len(f.Placements), len(f.Text.Badges))
		}
		tops[f.Placements[0].TopLeft.Y], badges[f.Text.Badges[0].At] = true, true
	}
	if len(tops) != 2 {
		t.Errorf("premise: the sprite breathes, at %v", tops)
	}
	if len(badges) != 1 {
		t.Errorf("the badge bobbed with it: %v", badges)
	}
}

// Sixteen agents of one floor all named cc·src each wear the label and their own
// suffix, whole.
func TestSixteenAgentsNamedCcSrcEachWearTheirOwnSuffix(t *testing.T) {
	in := live(0, nightfall, nil)
	slots := make([]*agent.Slot, 0, 16)
	for i := range 16 {
		slots = append(slots, wearing(seated(string(rune('a'+i)), i, editing()), "cc·src"))
	}
	in.Agents = peopled(slots...)
	f := render(t, in)
	if len(f.Text.Badges) != 16 {
		t.Fatalf("%d badges", len(f.Text.Badges))
	}
	names := map[string]bool{}
	for _, b := range f.Text.Badges {
		if want := "cc·src" + text.SuffixOf(b.Agent).Tail(); b.Name.Text != want {
			t.Errorf("%v reads %q, want %q", b.Agent, b.Name.Text, want)
		}
		names[b.Name.Text] = true
	}
	if len(names) != 16 {
		t.Errorf("%d names for 16 agents", len(names))
	}
}

// An agent drawn nowhere has no badge: one leaving, one whose desk the layout
// lacks, one with no desk, one upstairs. Of them only those on the floor make a
// namesake of one who is drawn.
func TestAnAgentDrawnNowhereHasNoBadge(t *testing.T) {
	const label = "cc·api"
	drawn := wearing(seated("drawn", 0, editing()), label)
	unseated := wearing(seated("unseated", 0, editing()), label)
	unseated.Desk = nil
	upstairs := wearing(seated("upstairs", 1, editing()), label)
	upstairs.Desk.Floor = 1
	leaving := exiting(wearing(seated("leaving", 2, editing()), label))
	deskless := wearing(seated("deskless", 999, editing()), label)
	for _, tc := range []struct {
		name   string
		others []*agent.Slot
		shared bool
	}{
		{"off the floor", []*agent.Slot{unseated, upstairs}, false},
		{"leaving", []*agent.Slot{unseated, upstairs, leaving}, true},
		{"at a desk the layout lacks", []*agent.Slot{deskless}, true},
	} {
		f := render(t, live(0, nightfall, peopled(append([]*agent.Slot{drawn}, tc.others...)...)))
		if len(f.Text.Badges) != 1 || f.Text.Badges[0].Agent != drawn.ID {
			t.Errorf("%s: badges %+v, want only the drawn agent's", tc.name, f.Text.Badges)
			continue
		}
		want := label
		if tc.shared {
			want += text.SuffixOf(drawn.ID).Tail()
		}
		if got := f.Text.Badges[0].Name.Text; got != want {
			t.Errorf("%s: the drawn agent reads %q, want %q", tc.name, got, want)
		}
	}
}

// A leaver on its way to the elevator is drawn, so its badge hangs over it beside
// the badge of one who sits.
func TestALeaverMidWalkHasItsBadge(t *testing.T) {
	sits := wearing(seated("sits", 0, editing()), "cc·api")
	leaves := wearing(seated("leaves", 2, editing()), "cc·web")
	leaves.ExitingAt = new(nightfall)
	f := render(t, live(0, nightfall, peopled(sits, leaves)))
	if len(f.Text.Badges) != 2 || badgeFor(&f.Text, leaves.ID) == nil || badgeFor(&f.Text, sits.ID) == nil {
		t.Errorf("badges %+v, want the sitter's and the leaver's", f.Text.Badges)
	}
}

// badgeFor is id's badge in l, nil for none.
func badgeFor(l *text.Layer, id agent.ID) *text.Badge {
	for i := range l.Badges {
		if l.Badges[i].Agent == id {
			return &l.Badges[i]
		}
	}
	return nil
}

// The board and the indicator speak for the floor shown: its counts, its oldest
// agent, and its place among the building's floors, which one past the highest
// desk counts, or the floor shown where it is higher.
func TestTheSignsSpeakForTheFloorShown(t *testing.T) {
	ground := seated("ground", 0, agent.IdleActivity())
	ground.CreatedAt = nightfall.Add(-2 * time.Hour)
	upstairs := seated("upstairs", 1, agent.RequiresActionActivity(nil))
	upstairs.Desk.Floor = 1
	nobody := seated("nobody", 0, editing())
	nobody.Desk = nil
	whole := peopled(ground, upstairs, nobody)
	for _, tc := range []struct {
		agents        *agent.Scene
		floor         int
		mood, context string
		indicator     string
	}{
		{whole, 0, "○1 idle", "up 2h0m  F1/2", " ▲ F1 ▽ "},
		{whole, 1, "▲1 req", "up <1m  F2/2", " △ F2 ▼ "},
		{whole, 3, "— office empty —", "up <1m  F4/4", " △ F4 ▼ "},
		{peopled(ground), 0, "○1 idle", "up 2h0m", " △ F1 ▽ "},
		{nil, 0, "— office empty —", "up <1m", " △ F1 ▽ "},
	} {
		in := live(tc.floor, nightfall, tc.agents)
		in.Timing = clock.Still.Timing(nightfall)
		signs := render(t, in).Text.Signs
		if len(signs) != 4 {
			t.Fatalf("floor %d: %d signs", tc.floor, len(signs))
		}
		got := []string{lineOf(&signs[0]), lineOf(&signs[1]), lineOf(&signs[2]), lineOf(&signs[3])}
		if want := []string{"tuios-agent-floor", tc.mood, tc.context, tc.indicator}; !slices.Equal(got, want) {
			t.Errorf("floor %d: %q, want %q", tc.floor, got, want)
		}
	}
}

// A Still floor's wall board holds its flap: an instant where the same office under
// Full rolls its board within one beat leaves the Still board as it was. The text,
// like the pixels, is the input's alone.
func TestAStillFloorHoldsItsWallBoardFlap(t *testing.T) {
	agents := peopled(wearing(seated("typist", 0, editing()), "cc·api"))
	signsAt := func(m clock.Motion, at time.Time) []text.Run {
		in := live(0, at, agents)
		in.Timing = m.Timing(at)
		return render(t, in).Text.Signs
	}
	t0 := time.Unix(1_700_000_000, 0)
	rolling := time.Time{}
	for n := range 64 {
		at := t0.Add(time.Duration(n) * clock.FullTick)
		if !sameRuns(signsAt(clock.Full, at), signsAt(clock.Full, at.Add(clock.FullTick))) {
			rolling = at
			break
		}
	}
	if rolling.IsZero() {
		t.Fatal("a Full board rolls its flap within a cycle")
	}
	if !sameRuns(signsAt(clock.Still, rolling), signsAt(clock.Still, rolling.Add(clock.FullTick))) {
		t.Error("the Still board rolled")
	}
	if !sameRuns(signsAt(clock.Full, rolling), signsAt(clock.Full, rolling)) {
		t.Error("one instant, two boards")
	}
}

// Every cell a reference frame's text writes is one its image's mask leaves out:
// the terminal's text covers no pixel the comparison reads.
func TestTheReferenceMasksCoverEveryTextCell(t *testing.T) {
	e := testEngine(t)
	for _, r := range references {
		t.Run(r.name, func(t *testing.T) {
			f, want := rendered(t, e, r)
			mask := referenceMask(t, e, r.input(want.W(), want.H()))
			covered := func(what string, col, row, cells int) {
				for x := col; x < min(col+cells, f.Pixels.W()); x++ {
					for y := 2 * row; y < min(2*row+2, f.Pixels.H()); y++ {
						if !slices.ContainsFunc(mask, image.Pt(x, y).In) {
							t.Errorf("%s writes pixel (%d, %d), which the mask compares", what, x, y)
							return
						}
					}
				}
			}
			for _, b := range f.Text.Badges {
				w := text.Cells(text.BadgeMarker) + text.Cells(b.Name.Text)
				col, row, cells := text.LineAt(b.At, text.Over, w, f.Text.Within)
				covered("the badge "+b.Name.Text, col, row, cells)
			}
			for i := range f.Text.Signs {
				s := &f.Text.Signs[i]
				line := lineOf(s)
				col, row, cells := text.LineAt(s.At, s.Align, text.Cells(line), f.Text.Within)
				covered("the sign "+line, col, row, cells)
			}
			if r.agents > 0 && len(f.Text.Badges) != r.agents {
				t.Errorf("%d badges for %d agents", len(f.Text.Badges), r.agents)
			}
		})
	}
}

// snapshot is a reference image as the snapshot tool wrote it, a terminal cell
// 8 by 16 pixels, glyphs and all.
type snapshot struct {
	t   *testing.T
	img *image.RGBA
}

const snapshotCellW, snapshotCellH = 8, 16

func snapshotOf(t *testing.T, r reference) *snapshot {
	t.Helper()
	f, err := os.Open(refimg.Path(r.name + ".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	return &snapshot{t, rgba}
}

func (s *snapshot) pixel(x, y int) pix.RGB {
	c := s.img.RGBAAt(x, y)
	return pix.RGB{R: c.R, G: c.G, B: c.B}
}

// fill is cell (col, row)'s background: its top-left pixel, which no glyph reaches.
func (s *snapshot) fill(col, row int) pix.RGB { return s.pixel(col*snapshotCellW, row*snapshotCellH) }

// inked is whether some pixel of cell (col, row) is ink.
func (s *snapshot) inked(col, row int, ink pix.RGB) bool {
	for y := row * snapshotCellH; y < (row+1)*snapshotCellH; y++ {
		for x := col * snapshotCellW; x < (col+1)*snapshotCellW; x++ {
			if s.pixel(x, y) == ink {
				return true
			}
		}
	}
	return false
}

// glyphs checks that each glyph of spans, set from col on row, is in its ink, and
// is the column past them.
func (s *snapshot) glyphs(what string, spans []text.Span, col, row int) int {
	s.t.Helper()
	for _, sp := range spans {
		for cluster, cells := range text.Clusters(sp.Glyphs()) {
			if cluster != " " && !s.inked(col, row, sp.Ink) {
				s.t.Errorf("%s: %q at (%d, %d) is not in %v", what, cluster, col, row, sp.Ink)
			}
			col += cells
		}
	}
	return col
}

// plated checks that a line's plate covers exactly the cells from col on row, and
// no more.
func (s *snapshot) plated(what string, plate pix.RGB, col, row, cells int) {
	s.t.Helper()
	for x := col; x < col+cells; x++ {
		if s.fill(x, row) != plate {
			s.t.Errorf("%s: cell (%d, %d) is off its plate", what, x, row)
		}
	}
	if s.fill(col-1, row) == plate || s.fill(col+cells, row) == plate {
		s.t.Errorf("%s: the plate runs past cells %d to %d", what, col, col+cells)
	}
}

// endsAt checks that no glyph of spans' inks is on row from col to end: the line
// stops where the frame's does.
func (s *snapshot) endsAt(what string, spans []text.Span, col, end, row int) {
	s.t.Helper()
	for x := col; x < end; x++ {
		for _, sp := range spans {
			if s.inked(x, row, sp.Ink) {
				s.t.Errorf("%s: the reference's line runs on to cell %d", what, x)
			}
		}
	}
}

// The reference images are of the terminal, so its text is in them, drawn in
// cells: each badge and the floor indicator on its plate over exactly the cells
// this frame sets it in, each glyph of theirs and of the board's lines in the ink
// this frame gives it. The brand is ours, so only the start it shares with the
// reference's is read.
func TestTheReferenceImagesShowTheTextWhereTheFrameSetsIt(t *testing.T) {
	e := testEngine(t)
	for _, r := range references {
		t.Run(r.name, func(t *testing.T) {
			f, _ := rendered(t, e, r)
			shot := snapshotOf(t, r)
			lineAt := func(r *text.Run) (int, int, int) {
				return text.LineAt(r.At, r.Align, text.Cells(lineOf(r)), f.Text.Within)
			}
			for _, b := range f.Text.Badges {
				w := text.Cells(text.BadgeMarker) + text.Cells(b.Name.Text)
				col, row, cells := text.LineAt(b.At, text.Over, w, f.Text.Within)
				shot.plated(b.Name.Text, b.Plate, col, row, cells)
				shot.glyphs(b.Name.Text, []text.Span{{Text: text.BadgeMarker, Ink: b.Marker}, b.Name}, col, row)
			}
			signs := f.Text.Signs
			brandCol, brandRow, _ := lineAt(&signs[0])
			shot.glyphs("the brand", []text.Span{{Text: "pix", Ink: signs[0].Spans[0].Ink}}, brandCol, brandRow)
			for _, s := range signs[1:3] {
				col, row, _ := lineAt(&s)
				end := shot.glyphs(lineOf(&s), s.Spans, col, row)
				shot.endsAt(lineOf(&s), s.Spans, end, f.Layout.Board().Right(), row)
			}
			ind := &signs[3]
			col, row, cells := lineAt(ind)
			shot.plated(lineOf(ind), *ind.Plate, col, row, cells)
			shot.glyphs(lineOf(ind), ind.Spans, col+1, row)
		})
	}
}
