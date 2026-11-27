package agent

import "time"

// ContextUse is how full a pane's context window is, as tuios states it; 0 and
// nil are not stated.
type ContextUse struct {
	Tokens, Window int64
	Percent        *int
	Near           bool
}

// Clone returns a copy sharing no memory with c.
func (c ContextUse) Clone() ContextUse {
	c.Percent = ClonePtr(c.Percent)
	return c
}

// Equal compares by value, following Percent.
func (c ContextUse) Equal(o ContextUse) bool {
	return c.Tokens == o.Tokens && c.Window == o.Window && c.Near == o.Near &&
		EqPtr(c.Percent, o.Percent)
}

// SubagentState is where one subagent stands.
type SubagentState uint8

// The subagent states. SubagentRunning is the zero, and also any state this
// office does not know.
const (
	SubagentRunning SubagentState = iota
	SubagentDone
	SubagentFailed
	SubagentStopped
)

// Subagent is one row of a pane's subagent_list. Its strings are display lines,
// "" for none; EndedAt is nil while it runs.
type Subagent struct {
	ID, Type, Description string
	State                 SubagentState
	Now, Last, Result     string
	Tools                 int
	StartedAt             time.Time
	EndedAt               *time.Time
}

// Clone returns a copy sharing no memory with s.
func (s *Subagent) Clone() Subagent {
	c := *s
	c.EndedAt = ClonePtr(s.EndedAt)
	return c
}

// Equal compares by value; times compare as instants.
func (s *Subagent) Equal(o *Subagent) bool {
	if s == nil || o == nil {
		return s == o
	}
	return s.ID == o.ID && s.Type == o.Type && s.Description == o.Description &&
		s.State == o.State && s.Now == o.Now && s.Last == o.Last &&
		s.Result == o.Result && s.Tools == o.Tools &&
		s.StartedAt.Equal(o.StartedAt) && eqTimePtr(s.EndedAt, o.EndedAt)
}

func cloneSubagents(src []Subagent) []Subagent {
	if src == nil {
		return nil
	}
	out := make([]Subagent, len(src))
	for i := range src {
		out[i] = src[i].Clone()
	}
	return out
}

func eqContext(a, b *ContextUse) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func eqSubagents(a, b []Subagent) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(&b[i]) {
			return false
		}
	}
	return true
}

// sameFacts compares what tuios tells beyond a slot's state.
func (s *Slot) sameFacts(o *Slot) bool {
	return EqPtr(s.Prompt, o.Prompt) && EqPtr(s.Cost, o.Cost) &&
		eqContext(s.Context, o.Context) && eqSubagents(s.Subagents, o.Subagents) &&
		s.Sub.Equal(o.Sub)
}
