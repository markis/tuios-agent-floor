package agent

import (
	"sort"
	"strings"
	"time"
	"unicode"
)

// ExitGrace is how long a leaving slot stays for its walk out: the reducer
// reaps an exiting slot after it, and the exit walk is compressed to finish
// inside it (core:state/reducer/mod.rs:25 EXIT_GRACE_WINDOW).
const ExitGrace = 4500 * time.Millisecond

// MaxFloors is the number of office floors a Scene tracks.
const MaxFloors = 10

// FloorDesk is a desk on one floor: floor-local, never an office-wide index,
// so a desk keeps its index when another floor's capacity changes.
type FloorDesk struct{ Floor, Index int }

// ToolKind is the semantic category of the tool a Running slot runs, derived
// once at slot entry so deciders match a typed kind instead of re-parsing text.
//
// The zero value is ToolOther, so a kind nobody set is no delegation. The
// reference lists Task first; here Other leads and the rest keep its order.
type ToolKind int

const (
	// ToolOther is anything else, including a detail-less Running.
	ToolOther ToolKind = iota
	// ToolTask is a subagent dispatch.
	ToolTask
	// ToolEdit is Edit, Write or MultiEdit.
	ToolEdit
	// ToolRead is Read.
	ToolRead
	// ToolBash is Bash.
	ToolBash
	// ToolSearch is Grep or Glob.
	ToolSearch
)

// ToolKindFromDetail is the one production derivation, run by the reducer at
// slot entry. A nil detail is ToolOther.
func ToolKindFromDetail(d *ToolDetail) ToolKind {
	switch {
	case d == nil:
		return ToolOther
	case d.IsTask():
		return ToolTask
	}
	return ToolKindFromDisplay(d.display)
}

// ToolKindFromDisplay maps the first alphanumeric token of a display label to a
// kind. It has no arm for "Agent", "Task" or "Delegating": delegation is
// carried by the typed detail, and a generic tool spelling those words must not
// inherit delegation policy.
func ToolKindFromDisplay(display string) ToolKind {
	head := display
	if i := strings.IndexFunc(display, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }); i >= 0 {
		head = display[:i]
	}
	switch head {
	case "Edit", "Write", "MultiEdit":
		return ToolEdit
	case "Read":
		return ToolRead
	case "Bash":
		return ToolBash
	case "Grep", "Glob":
		return ToolSearch
	}
	return ToolOther
}

// ActivityKind is what an agent slot is doing.
type ActivityKind int

const (
	// ActivityIdle: nothing the wire shows in flight.
	ActivityIdle ActivityKind = iota
	// ActivityRunning: an item runs, or its open turn shows.
	ActivityRunning
	// ActivityRequiresAction: blocked on a permission or input prompt.
	ActivityRequiresAction
)

// ToolUse is a tool call inside a turn.
type ToolUse struct {
	ToolUseID *string
	Detail    *string
	// Target is what the tool works on, a display line; nil for none.
	Target *string
	Kind   ToolKind
}

// Activity is what an agent slot is doing right now. Item is set only for
// Running (nil while an open turn shows none); Reason only for RequiresAction.
type Activity struct {
	Kind   ActivityKind
	Item   *ToolUse
	Reason *string
}

// IdleActivity is Idle.
func IdleActivity() Activity { return Activity{} }

// RunningActivity is Running with item (nil when the turn shows none).
func RunningActivity(item *ToolUse) Activity { return Activity{Kind: ActivityRunning, Item: item} }

// RequiresActionActivity is RequiresAction with reason (nil when none given).
func RequiresActionActivity(reason *string) Activity {
	return Activity{Kind: ActivityRequiresAction, Reason: reason}
}

// Equal compares by value, following pointers.
func (a Activity) Equal(b Activity) bool {
	if a.Kind != b.Kind || !EqPtr(a.Reason, b.Reason) {
		return false
	}
	if (a.Item == nil) != (b.Item == nil) {
		return false
	}
	return a.Item == nil || a.Item.Equal(*b.Item)
}

func (a Activity) clone() Activity {
	a.Reason = ClonePtr(a.Reason)
	if a.Item != nil {
		a.Item = new(a.Item.Clone())
	}
	return a
}

// Clone returns a copy sharing no memory with t.
func (t ToolUse) Clone() ToolUse {
	t.ToolUseID, t.Detail, t.Target = ClonePtr(t.ToolUseID), ClonePtr(t.Detail), ClonePtr(t.Target)
	return t
}

// Equal compares by value, following pointers.
func (t ToolUse) Equal(o ToolUse) bool {
	return t.Kind == o.Kind && EqPtr(t.ToolUseID, o.ToolUseID) && EqPtr(t.Detail, o.Detail) &&
		EqPtr(t.Target, o.Target)
}

// LabelProvenance records how a label came to be, so whether a later label
// replaces it does not rest on string-shape sniffing.
type LabelProvenance int

const (
	// ProvOrdinalGhost: a "{prefix}#N" ordinal minted with no cwd; upgradable.
	ProvOrdinalGhost LabelProvenance = iota
	// ProvPrefixFallback: a bare registry prefix from an empty-cwd fallback; upgradable.
	ProvPrefixFallback
	// ProvCwdDerived: derived from the cwd basename; real information.
	ProvCwdDerived
	// ProvRenamed: externally supplied name; real information.
	ProvRenamed
)

// LabelSep separates a label's source prefix from the rest ("cc·repo").
const LabelSep = '·'

// Label is a slot's display label and the provenance it was minted with.
type Label struct {
	Text       string
	Provenance LabelProvenance
}

// JoinLabel spells prefix, LabelSep, rest; every writer joins through here.
func JoinLabel(prefix, rest string) string { return prefix + string(LabelSep) + rest }

// OrdinalGhost mints a no-information ordinal label.
func OrdinalGhost(text string) Label { return Label{text, ProvOrdinalGhost} }

// PrefixFallback mints a bare-prefix label.
func PrefixFallback(text string) Label { return Label{text, ProvPrefixFallback} }

// CwdDerived mints a cwd-basename label.
func CwdDerived(text string) Label { return Label{text, ProvCwdDerived} }

// Renamed mints an externally named label.
func Renamed(text string) Label { return Label{text, ProvRenamed} }

// IsUpgradable reports whether this is a placeholder any later label replaces.
func (l Label) IsUpgradable() bool {
	return l.Provenance == ProvOrdinalGhost || l.Provenance == ProvPrefixFallback
}

// YieldsTo reports whether incoming replaces l: a rename replaces any label,
// anything else only a placeholder.
func (l Label) YieldsTo(incoming Label) bool {
	return incoming.Provenance == ProvRenamed || l.IsUpgradable()
}

// YieldsToHint reports whether a LabelHint's label replaces l: as YieldsTo,
// unless a rename named l.
func (l Label) YieldsToHint(hint Label) bool {
	return l.Provenance != ProvRenamed && l.YieldsTo(hint)
}

// EffortObservation is a raw effort string and when it was last observed.
type EffortObservation struct {
	Value  string
	SeenAt time.Time
}

// UsageObservation is the most recent Usage reading: its size and apply time.
type UsageObservation struct {
	Delta  uint64
	SeenAt time.Time
}

// Today is what every agent did on one day, counted as it happened.
type Today struct {
	Day       Day
	Tokens    uint64
	ToolCalls uint64
}

// Slot is one live agent's full state. Optional fields follow the package
// convention (see the package comment).
type Slot struct {
	ID     ID
	Source string // registry name, e.g. "claude-code"
	Cwd    string // working directory
	// Host is the machine the agent runs on, "" for this one.
	Host  string
	Label Label
	State Activity
	// StateStartedAt is when the current State was entered.
	StateStartedAt time.Time
	// LastEventAt is the time of the most recent event of any type, put off by what has
	// passed since with nobody there to hear.
	LastEventAt time.Time
	// CreatedAt is when the slot was first created.
	CreatedAt time.Time
	// Seq is the slot's place in the order the office first saw its agent: it
	// grows with each new slot (Scene.NextSeq), follows tuios's row order within
	// one read, and a slot keeps it for as long as it lives.
	Seq uint64
	// ArrivedAt anchors the entry walk, set as the slot takes a desk; nil seats
	// it at its desk from its first frame.
	ArrivedAt *time.Time
	// ExitingAt is set when SessionEnd arrived but the slot is held for the exit
	// animation.
	ExitingAt *time.Time
	// Desk is nil while unseated: counted, drawn nowhere.
	Desk          *FloorDesk
	ToolCallCount uint32
	RunningMS     uint64
	// UnknownCwd marks Cwd as a placeholder.
	UnknownCwd bool
	// ParentID is the dispatching parent of a subagent slot.
	ParentID *ID
	// Model is the raw model string last observed.
	Model *string
	// Effort is the raw effort observation last seen.
	Effort *EffortObservation
	// TokensUsed is the session-cumulative fresh tokens.
	TokensUsed uint64
	LastUsage  *UsageObservation
	// Prompt is a pane's last prompt's first line.
	Prompt *string
	// Cost is a pane's cost as its feed spells it.
	Cost    *string
	Context *ContextUse
	// Subagents is a pane's list, in tuios's order; nil for none.
	Subagents []Subagent
	// Sub is a subagent slot's own row; nil for a pane.
	Sub *Subagent
}

// ClaimsADesk reports whether the slot holds a desk or, staying, takes the next
// free one. One walking out without a desk never takes one.
func (s *Slot) ClaimsADesk() bool { return s.Desk != nil || s.ExitingAt == nil }

// Clone returns a deep copy sharing no memory with s.
func (s *Slot) Clone() *Slot {
	c := *s
	c.State = s.State.clone()
	c.ArrivedAt, c.ExitingAt = ClonePtr(s.ArrivedAt), ClonePtr(s.ExitingAt)
	c.Desk = ClonePtr(s.Desk)
	c.ParentID = ClonePtr(s.ParentID)
	c.Model = ClonePtr(s.Model)
	c.Effort = ClonePtr(s.Effort)
	c.LastUsage = ClonePtr(s.LastUsage)
	c.Prompt, c.Cost = ClonePtr(s.Prompt), ClonePtr(s.Cost)
	if s.Context != nil {
		ctx := s.Context.Clone()
		c.Context = &ctx
	}
	c.Subagents = cloneSubagents(s.Subagents)
	if s.Sub != nil {
		sub := s.Sub.Clone()
		c.Sub = &sub
	}
	return &c
}

// Equal compares every field; times compare as instants.
func (s *Slot) Equal(o *Slot) bool {
	if s == nil || o == nil {
		return s == o
	}
	return s.sameIdentity(o) && s.sameTimes(o) &&
		s.State.Equal(o.State) && EqPtr(s.Desk, o.Desk) &&
		s.ToolCallCount == o.ToolCallCount && s.RunningMS == o.RunningMS &&
		EqPtr(s.Model, o.Model) && eqEffort(s.Effort, o.Effort) &&
		s.TokensUsed == o.TokensUsed && eqUsage(s.LastUsage, o.LastUsage) &&
		s.sameFacts(o)
}

// sameIdentity compares what says which session a slot is and where it runs.
func (s *Slot) sameIdentity(o *Slot) bool {
	return s.ID == o.ID && s.Seq == o.Seq && s.Source == o.Source &&
		s.Cwd == o.Cwd && s.Host == o.Host && s.UnknownCwd == o.UnknownCwd && s.Label == o.Label &&
		EqPtr(s.ParentID, o.ParentID)
}

// sameTimes compares a slot's own times, as instants.
func (s *Slot) sameTimes(o *Slot) bool {
	return s.StateStartedAt.Equal(o.StateStartedAt) && s.LastEventAt.Equal(o.LastEventAt) &&
		s.CreatedAt.Equal(o.CreatedAt) &&
		eqTimePtr(s.ArrivedAt, o.ArrivedAt) && eqTimePtr(s.ExitingAt, o.ExitingAt)
}

// Scene is the whole-office snapshot the reducer maintains and the render layer
// reads. It is copied on publish: Clone is deep and Equal tells a change from a
// repeat. Agents is only ever iterated through Sorted.
type Scene struct {
	Agents map[ID]*Slot
	// Caps is the desk capacity per floor.
	Caps [MaxFloors]int
	// Today is the day's count; nil while the day has none.
	Today *Today
	// Arrivals counts the slots ever created here: the next Slot.Seq.
	Arrivals uint64
}

// NextSeq is the Seq for a slot being created: 0, then one more each time. It
// counts for the life of the scene, not of a slot, so a slot deleted and made
// again is a new arrival.
func (s *Scene) NextSeq() uint64 {
	n := s.Arrivals
	s.Arrivals++
	return n
}

// NewScene is an empty scene with the given per-floor desk capacities.
func NewScene(caps *[MaxFloors]int) *Scene {
	return &Scene{Agents: map[ID]*Slot{}, Caps: *caps}
}

// UniformScene is a scene with the same capacity on every floor.
func UniformScene(capacity int) *Scene {
	var caps [MaxFloors]int
	for i := range caps {
		caps[i] = capacity
	}
	return NewScene(&caps)
}

// TotalCapacity is the desk count across all floors.
func (s *Scene) TotalCapacity() int {
	n := 0
	for _, c := range s.Caps {
		n += c
	}
	return n
}

// Sorted returns the slots ordered by id: the one deterministic way to iterate.
func (s *Scene) Sorted() []*Slot {
	out := make([]*Slot, 0, len(s.Agents))
	for _, sl := range s.Agents {
		out = append(out, sl)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Clone returns a deep copy sharing no memory with s; nil clones to nil.
func (s *Scene) Clone() *Scene {
	if s == nil {
		return nil
	}
	c := &Scene{Agents: make(map[ID]*Slot, len(s.Agents)), Caps: s.Caps, Today: ClonePtr(s.Today), Arrivals: s.Arrivals}
	for id, sl := range s.Agents {
		c.Agents[id] = sl.Clone()
	}
	return c
}

// Equal compares everything a drawing could depend on, times as instants. It
// does not depend on map order.
func (s *Scene) Equal(o *Scene) bool {
	if s == nil || o == nil {
		return s == o
	}
	if s.Caps != o.Caps || s.Arrivals != o.Arrivals || len(s.Agents) != len(o.Agents) || !EqPtr(s.Today, o.Today) {
		return false
	}
	for id, a := range s.Agents {
		b, ok := o.Agents[id]
		if !ok || !a.Equal(b) {
			return false
		}
	}
	return true
}

// ClonePtr returns a pointer to a copy of *p; nil clones to nil.
func ClonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// EqPtr compares two optional values: two nils are equal, a nil and a value
// are not, otherwise the values decide.
func EqPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func eqTimePtr(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func eqEffort(a, b *EffortObservation) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Value == b.Value && a.SeenAt.Equal(b.SeenAt)
}

func eqUsage(a, b *UsageObservation) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Delta == b.Delta && a.SeenAt.Equal(b.SeenAt)
}

// Day is a civil date on the counting reducer's own calendar.
type Day struct{ Year, Month, Dom int }

// ToolDetail is structured tool detail: a subagent dispatch, or any other tool
// with a display label.
type ToolDetail struct {
	task    bool
	display string
}

// TaskDetail is a subagent dispatch.
func TaskDetail() *ToolDetail { return &ToolDetail{task: true} }

// GenericDetail is any other tool, labeled display (for example "Bash: ls").
func GenericDetail(display string) *ToolDetail { return &ToolDetail{display: display} }

// ToolDetailFromName maps a tool NAME to its detail: "Agent" (Claude Code's
// dispatch tool) is a Task, anything else generic.
func ToolDetailFromName(name string) *ToolDetail {
	if name == "Agent" {
		return TaskDetail()
	}
	return GenericDetail(name)
}

// Display is the user-facing label.
func (d *ToolDetail) Display() string {
	if d.task {
		return "Delegating"
	}
	return d.display
}

// IsTask reports whether this is the Task delegation category.
func (d *ToolDetail) IsTask() bool { return d.task }
