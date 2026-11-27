package agent

import (
	"reflect"
	"sort"
	"testing"
	"time"
)

func makeSlot(id ID, deskIndex int) *Slot {
	now := epoch.Add(1000 * time.Second)
	arrived := now
	return &Slot{
		ID:             id,
		Source:         "claude-code",
		Cwd:            "/repo",
		Label:          Renamed("a0"),
		State:          IdleActivity(),
		StateStartedAt: now,
		LastEventAt:    now,
		CreatedAt:      now,
		ArrivedAt:      &arrived,
		Desk:           desk(0, deskIndex),
	}
}

func TestToolKindFromDisplay(t *testing.T) {
	cases := map[string]ToolKind{
		"Edit":            ToolEdit,
		"Write: a.go":     ToolEdit,
		"MultiEdit · x":   ToolEdit,
		"Read":            ToolRead,
		"Read · src/m.rs": ToolRead,
		"Bash":            ToolBash,
		"Bash: ls":        ToolBash,
		"Grep":            ToolSearch,
		"Glob/x":          ToolSearch,
		"Reading":         ToolOther,
		"edit":            ToolOther,
		"":                ToolOther,
		"Delegating":      ToolOther,
		"Agent":           ToolOther,
		"Task":            ToolOther,
		"WebFetch":        ToolOther,
	}
	for in, want := range cases {
		if got := ToolKindFromDisplay(in); got != want {
			t.Errorf("ToolKindFromDisplay(%q) = %v want %v", in, got, want)
		}
	}
}

func TestToolKindFromDetail(t *testing.T) {
	if ToolKindFromDetail(TaskDetail()) != ToolTask {
		t.Error("task detail")
	}
	if ToolKindFromDetail(GenericDetail("Bash: ls")) != ToolBash {
		t.Error("generic bash")
	}
	// A generic tool spelling the delegation words inherits no delegation policy.
	for _, w := range []string{"Agent", "Task", "Delegating"} {
		if ToolKindFromDetail(GenericDetail(w)) == ToolTask {
			t.Errorf("generic %q became Task", w)
		}
	}
	if ToolKindFromDetail(nil) != ToolOther {
		t.Error("nil detail is Other")
	}
}

func TestToolKindZeroValueIsOtherAndTheRestKeepTheReferenceOrder(t *testing.T) {
	var zero ToolKind
	if zero != ToolOther || (ToolUse{}).Kind != ToolOther {
		t.Errorf("zero kind = %v, want ToolOther", zero)
	}
	// The reference's order is Task, Edit, Read, Bash, Search, Other; Other
	// moved to the front for the zero value and the rest follow in that order.
	for want, kind := range []ToolKind{ToolOther, ToolTask, ToolEdit, ToolRead, ToolBash, ToolSearch} {
		if int(kind) != want {
			t.Errorf("kind %d has value %d", want, kind)
		}
	}
}

func TestLabelJoinAndText(t *testing.T) {
	if got := JoinLabel("cc", "repo"); got != "cc·repo" {
		t.Fatalf("got %q", got)
	}
	if LabelSep != '·' {
		t.Fatal("separator")
	}
}

func TestLabelUpgradability(t *testing.T) {
	ghost, prefix := OrdinalGhost("cc#1"), PrefixFallback("cc")
	cwd, renamed := CwdDerived("cc·repo"), Renamed("lead")
	for _, l := range []Label{ghost, prefix} {
		if !l.IsUpgradable() {
			t.Errorf("%v should be upgradable", l)
		}
	}
	for _, l := range []Label{cwd, renamed} {
		if l.IsUpgradable() {
			t.Errorf("%v should not be upgradable", l)
		}
	}
}

func TestLabelYieldsTo(t *testing.T) {
	ghost, cwd, renamed := OrdinalGhost("g"), CwdDerived("c"), Renamed("r")
	// A rename replaces any label; anything else replaces only a placeholder.
	for _, cur := range []Label{ghost, PrefixFallback("p"), cwd, renamed} {
		if !cur.YieldsTo(Renamed("n")) {
			t.Errorf("%v must yield to a rename", cur)
		}
	}
	if !ghost.YieldsTo(cwd) || !PrefixFallback("p").YieldsTo(cwd) {
		t.Error("placeholders yield to real information")
	}
	if cwd.YieldsTo(CwdDerived("d")) || cwd.YieldsTo(ghost) || renamed.YieldsTo(cwd) {
		t.Error("real labels yield only to a rename")
	}
}

func TestLabelYieldsToHint(t *testing.T) {
	hint := CwdDerived("h")
	if Renamed("r").YieldsToHint(hint) || Renamed("r").YieldsToHint(Renamed("n")) {
		t.Error("a rename's name is never replaced by a hint")
	}
	if !OrdinalGhost("g").YieldsToHint(hint) || !PrefixFallback("p").YieldsToHint(hint) {
		t.Error("a placeholder takes a hint")
	}
	if CwdDerived("c").YieldsToHint(hint) {
		t.Error("a cwd label keeps its place against a hint")
	}
}

func TestActivityConstructors(t *testing.T) {
	if IdleActivity().Kind != ActivityIdle {
		t.Error("idle")
	}
	item := &ToolUse{Kind: ToolRead}
	a := RunningActivity(item)
	if a.Kind != ActivityRunning || a.Item != item {
		t.Error("running")
	}
	reason := "permission: Bash"
	r := RequiresActionActivity(&reason)
	if r.Kind != ActivityRequiresAction || r.Reason == nil || *r.Reason != reason {
		t.Error("requires action")
	}
	if IdleActivity().Equal(RunningActivity(nil)) || RunningActivity(nil).Equal(RunningActivity(item)) {
		t.Error("distinct activities compared equal")
	}
	if !RunningActivity(&ToolUse{Kind: ToolRead}).Equal(RunningActivity(&ToolUse{Kind: ToolRead})) {
		t.Error("equal items by value")
	}
}

func TestClaimsADesk(t *testing.T) {
	s := makeSlot(1, 0)
	if !s.ClaimsADesk() {
		t.Error("seated slot")
	}
	s.Desk = nil
	if !s.ClaimsADesk() {
		t.Error("unseated, staying")
	}
	e := epoch
	s.ExitingAt = &e
	if s.ClaimsADesk() {
		t.Error("unseated and walking out claims nothing")
	}
	s.Desk = desk(0, 0)
	if !s.ClaimsADesk() {
		t.Error("seated and walking out keeps its desk")
	}
}

func TestSortedIsByID(t *testing.T) {
	s := UniformScene(8)
	for _, id := range []ID{9, 2, 7, 1 << 63, 0} {
		s.Agents[id] = makeSlot(id, 0)
	}
	got := s.Sorted()
	if !sort.SliceIsSorted(got, func(i, j int) bool { return got[i].ID < got[j].ID }) || len(got) != 5 {
		t.Fatalf("not sorted: %v", got)
	}
}

// ---- Clone and Equal ----

func fullSlot(id ID) *Slot {
	t := epoch.Add(5 * time.Second)
	str := func(s string) *string { return &s }
	parent := ID(99)
	s := makeSlot(id, 3)
	s.Label = CwdDerived("cc·repo")
	s.State = RunningActivity(&ToolUse{ToolUseID: str("tu"), Detail: str("Read · a"), Target: str("x.go"), Kind: ToolRead})
	s.ArrivedAt = &t
	exit := t.Add(time.Second)
	s.ExitingAt = &exit
	s.ToolCallCount = 3
	s.RunningMS = 4
	s.UnknownCwd = true
	s.Host = "build"
	s.ParentID = &parent
	s.Model = str("m")
	s.Effort = &EffortObservation{Value: "high", SeenAt: t}
	s.TokensUsed = 7
	s.LastUsage = &UsageObservation{Delta: 8, SeenAt: t}
	pct := 61
	end := t.Add(2 * time.Second)
	sub := func(n string) Subagent {
		return Subagent{
			ID: "id" + n, Type: "type" + n, Description: "desc" + n, State: SubagentFailed,
			Now: "now" + n, Last: "last" + n, Result: "result" + n, Tools: 1,
			StartedAt: t, EndedAt: &end,
		}
	}
	s.Prompt, s.Cost = str("prompt"), str("$1.20")
	s.Context = &ContextUse{Tokens: 1, Window: 2, Percent: &pct, Near: true}
	s.Subagents = []Subagent{sub("1")}
	own := sub("2")
	s.Sub = &own
	return s
}

// fixtureScenes builds fresh scenes on every call, so a test can hold a saved
// copy that no Clone bug can alias.
func fixtureScenes() map[string]*Scene {
	full := NewScene(&[MaxFloors]int{4, 3, 2})
	full.Agents[1] = fullSlot(1)
	full.Agents[2] = makeSlot(2, 1)
	full.Agents[2].Desk = nil
	full.Agents[2].ArrivedAt = nil
	full.Today = &Today{Day: Day{2026, 11, 24}, Tokens: 9, ToolCalls: 10}
	empty := UniformScene(1)
	empty.Agents[5] = makeSlot(5, 0)
	return map[string]*Scene{"full": full, "no-today": empty}
}

// walk calls visit for every leaf under v, in a deterministic order. A nil
// pointer is itself a leaf. It fails the test on a field it cannot set.
func walk(t *testing.T, v reflect.Value, visit func(reflect.Value)) {
	t.Helper()
	if v.Type() == reflect.TypeFor[time.Time]() {
		visit(v)
		return
	}
	switch v.Kind() { //nolint:exhaustive // every kind not listed is a leaf
	case reflect.Struct:
		for i := range v.NumField() {
			if !v.Field(i).CanSet() {
				t.Fatalf("%s.%s is unexported or unsettable; the reflective test cannot reach it", v.Type(), v.Type().Field(i).Name)
			}
			walk(t, v.Field(i), visit)
		}
	case reflect.Pointer:
		if v.IsNil() {
			visit(v)
		} else {
			walk(t, v.Elem(), visit)
		}
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].Uint() < keys[j].Uint() })
		for _, k := range keys {
			e := v.MapIndex(k)
			if e.Kind() != reflect.Pointer || e.IsNil() {
				t.Fatalf("map element %s is not a non-nil pointer", e.Type())
			}
			walk(t, e.Elem(), visit)
		}
	case reflect.Array, reflect.Slice:
		for i := range v.Len() {
			walk(t, v.Index(i), visit)
		}
	default:
		visit(v)
	}
}

func mutate(v reflect.Value) {
	if v.Type() == reflect.TypeFor[time.Time]() {
		v.Set(reflect.ValueOf(v.Interface().(time.Time).Add(time.Nanosecond)))
		return
	}
	switch v.Kind() { //nolint:exhaustive // a kind not listed fails the test
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(v.Int() + 1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(v.Uint() + 1)
	case reflect.String:
		v.SetString(v.String() + "x")
	default:
		panic("unhandled leaf kind " + v.Kind().String())
	}
}

func countLeaves(t *testing.T, s *Scene) int {
	t.Helper()
	n := 0
	walk(t, reflect.ValueOf(s).Elem(), func(reflect.Value) { n++ })
	return n
}

func TestCloneSharesNoMemoryAndEqualSeesEveryField(t *testing.T) {
	for name, orig := range fixtureScenes() {
		saved := fixtureScenes()[name]
		t.Run(name, func(t *testing.T) {
			if c := orig.Clone(); !reflect.DeepEqual(orig, c) || !orig.Equal(c) {
				t.Fatal("a fresh clone must equal its source")
			}
			n := countLeaves(t, orig)
			if n < 20 {
				t.Fatalf("only %d leaves walked; the walker is not reaching the fields", n)
			}
			for i := range n {
				c := orig.Clone()
				k := 0
				var kind reflect.Kind
				walk(t, reflect.ValueOf(c).Elem(), func(v reflect.Value) {
					if k == i {
						kind = v.Kind()
						mutate(v)
					}
					k++
				})
				if !reflect.DeepEqual(orig, saved) {
					t.Fatalf("leaf %d (%v): mutating the clone changed the original", i, kind)
				}
				if orig.Equal(c) || c.Equal(orig) {
					t.Fatalf("leaf %d (%v): Equal missed a changed field", i, kind)
				}
			}
		})
	}
}

func TestCloneMapMembership(t *testing.T) {
	orig, saved := fixtureScenes()["full"], fixtureScenes()["full"]
	c := orig.Clone()
	delete(c.Agents, 1)
	c.Agents[77] = makeSlot(77, 0)
	if !reflect.DeepEqual(orig, saved) {
		t.Fatal("original changed")
	}
	if orig.Equal(c) || c.Equal(orig) {
		t.Fatal("Equal missed a different agent set")
	}
	// Same size, different key.
	d := orig.Clone()
	d.Agents[3] = d.Agents[2]
	delete(d.Agents, 2)
	if orig.Equal(d) {
		t.Fatal("Equal missed a re-keyed agent")
	}
}

func TestEqualIgnoresInsertionOrderAndMonotonicClock(t *testing.T) {
	ids := []ID{5, 3, 9, 1, 7, 2, 8}
	build := func(order []ID) *Scene {
		s := UniformScene(8)
		for _, id := range order {
			s.Agents[id] = makeSlot(id, int(id))
		}
		return s
	}
	rev := make([]ID, len(ids))
	for i, id := range ids {
		rev[len(ids)-1-i] = id
	}
	for range 20 {
		if !build(ids).Equal(build(rev)) {
			t.Fatal("equal scenes compared unequal")
		}
	}
	a, b := build(ids), build(ids)
	a.Agents[1].LastEventAt = time.Now()
	b.Agents[1].LastEventAt = a.Agents[1].LastEventAt.Round(0) // strips monotonic reading
	if !a.Equal(b) {
		t.Fatal("same instant with and without a monotonic reading must be equal")
	}
	b.Agents[1].LastEventAt = b.Agents[1].LastEventAt.In(time.FixedZone("x", 3600))
	if !a.Equal(b) {
		t.Fatal("same instant in another zone must be equal")
	}
}

func TestEqualAndCloneOnNil(t *testing.T) {
	var a, b *Scene
	if !a.Equal(b) || a.Clone() != nil {
		t.Fatal("nil scenes")
	}
	if a.Equal(UniformScene(1)) || UniformScene(1).Equal(nil) {
		t.Fatal("nil vs non-nil")
	}
}

func TestNewSceneStartsEmpty(t *testing.T) {
	s := NewScene(&[MaxFloors]int{1, 2})
	if len(s.Agents) != 0 || s.Agents == nil || s.Today != nil || s.Caps[1] != 2 {
		t.Fatalf("%+v", s)
	}
}

func TestToolUseCloneSharesNothingAndEqualFollowsPointers(t *testing.T) {
	id, detail := "c", "Read: a"
	u := ToolUse{ToolUseID: &id, Detail: &detail, Kind: ToolRead}
	c := u.Clone()
	if !u.Equal(c) || c.ToolUseID == u.ToolUseID || c.Detail == u.Detail {
		t.Fatalf("clone %+v of %+v", c, u)
	}
	*c.ToolUseID = "other"
	if id != "c" || u.Equal(c) {
		t.Error("the clone shares memory or still equals")
	}
	if !(ToolUse{}).Equal(ToolUse{}) || u.Equal(ToolUse{Kind: ToolRead}) {
		t.Error("nil against value")
	}
	if ClonePtr[int](nil) != nil || !EqPtr[int](nil, nil) || EqPtr(new(1), nil) || !EqPtr(new(1), new(1)) || EqPtr(new(1), new(2)) {
		t.Error("ClonePtr or EqPtr")
	}
}

func TestToolDetailDisplay(t *testing.T) {
	if got := TaskDetail().Display(); got != "Delegating" {
		t.Fatalf("task display %q", got)
	}
	if !TaskDetail().IsTask() || GenericDetail("Bash: ls").IsTask() {
		t.Fatal("IsTask")
	}
	if got := GenericDetail("Bash: ls").Display(); got != "Bash: ls" {
		t.Fatalf("generic display %q", got)
	}
	if !ToolDetailFromName("Agent").IsTask() || ToolDetailFromName("Read").IsTask() {
		t.Fatal("Agent maps to Task, nothing else does")
	}
}

// core:state/reducer/mod.rs:25 EXIT_GRACE_WINDOW
func TestExitGraceIsTheReferences(t *testing.T) {
	if ExitGrace != 4500*time.Millisecond {
		t.Fatalf("ExitGrace = %v, want 4.5s", ExitGrace)
	}
}

func TestTheMachineIsPartOfASlotsIdentity(t *testing.T) {
	a, b := fullSlot(1), fullSlot(1)
	if !a.Equal(b) {
		t.Fatal("equal slots differ")
	}
	b.Host = "other"
	if a.Equal(b) {
		t.Error("slots on different machines are Equal")
	}
	if got := a.Clone().Host; got != "build" {
		t.Errorf("Clone Host = %q, want build", got)
	}
}
