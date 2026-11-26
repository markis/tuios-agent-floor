package tuios

import (
	"strings"
	"time"

	"tuios-office/internal/agent"
)

// exitGrace is how long a leaving slot stays for its walk-out: pixoffice's
// reducer's ExitGrace.
const exitGrace = 4500 * time.Millisecond

// Pane names the tuios pane a slot stands for.
type Pane struct{ Session, Window string }

// Lists is what the list verbs last returned.
type Lists struct {
	Agents  []AgentRow
	Windows map[string]WindowRow // by window_id
}

// PaneID is the slot id of an agent pane.
func PaneID(window string) agent.ID { return agent.FromParts("tuios", window) }

// SubagentID is the slot id of one subagent of a pane.
func SubagentID(window, sub string) agent.ID {
	return agent.FromParts("tuios-subagent", window+"\x00"+sub)
}

// ToolOf is the tool a "Tool: target" name shows: only the text before the first
// colon, display-safe, or nil when that is empty.
func ToolOf(name string) *agent.ToolUse {
	head, _, _ := strings.Cut(name, ":")
	head = agent.DisplaySafe(strings.TrimSpace(head))
	if head == "" {
		return nil
	}
	d := agent.ToolDetailFromName(head)
	return &agent.ToolUse{Detail: new(d.Display()), Kind: agent.ToolKindFromDetail(d)}
}

// ActivityOf is the office's activity for a tuios agent state.
func ActivityOf(state, message, blockedBy string, tool *agent.ToolUse) agent.Activity {
	switch state {
	case "working":
		return agent.RunningActivity(tool)
	case "needs_input":
		var parts []string
		for _, p := range []string{blockedBy, message} {
			if p != "" {
				parts = append(parts, p)
			}
		}
		if len(parts) == 0 {
			return agent.RequiresActionActivity(nil)
		}
		return agent.RequiresActionActivity(new(agent.DisplaySafe(strings.Join(parts, ": "))))
	case "errored":
		reason := "errored"
		if message != "" {
			reason += ": " + message
		}
		return agent.RequiresActionActivity(new(agent.DisplaySafe(reason)))
	}
	return agent.IdleActivity()
}

// Merge brings s.Agents in line with the rows: it adds, updates and sets leaving
// the slots of panes and subagents, and deletes those whose walk-out is over. It
// never seats anyone. tools is each pane's tool in flight, as the activity stream
// told it: an entry, nil included, wins over the row's meta "now". It returns the
// pane of every slot still staying.
func Merge(s *agent.Scene, l *Lists, tools map[agent.ID]*agent.ToolUse, now time.Time) map[agent.ID]Pane {
	for id, slot := range s.Agents {
		if slot.ExitingAt != nil && now.Sub(*slot.ExitingAt) >= exitGrace {
			delete(s.Agents, id)
		}
	}
	panes := map[agent.ID]Pane{}
	seen := map[agent.ID]bool{}
	for i := range l.Agents {
		row := &l.Agents[i]
		if row.State == "none" {
			continue
		}
		id := PaneID(row.WindowID)
		seen[id] = true
		pane := Pane{Session: row.Session, Window: row.WindowID}
		panes[id] = pane
		tool, known := tools[id]
		mergePane(s, id, row, l.Windows[row.WindowID], tool, known, now)
		for j := range row.SubagentList {
			sub := &row.SubagentList[j]
			sid := SubagentID(row.WindowID, sub.ID)
			seen[sid] = true
			mergeSubagent(s, sid, id, row, sub, now)
			panes[sid] = pane
		}
	}
	for id, slot := range s.Agents {
		if !seen[id] {
			leave(slot, now)
		}
	}
	for id := range panes {
		if slot := s.Agents[id]; slot == nil || slot.ExitingAt != nil {
			delete(panes, id)
		}
	}
	return panes
}

// mergePane adds or updates a pane's slot. known says the activity stream told of
// the pane's tool in flight (tool, nil for none); until it has, a working pane's
// meta "now" names it.
func mergePane(s *agent.Scene, id agent.ID, row *AgentRow, w WindowRow, tool *agent.ToolUse, known bool, now time.Time) {
	if !known && row.State == "working" {
		tool = ToolOf(row.Meta["now"])
	}
	act := ActivityOf(row.State, row.Message, row.BlockedBy, tool)
	started := time.Unix(0, row.AgentStateAt)
	slot := s.Agents[id]
	if slot == nil {
		slot = &agent.Slot{
			ID: id, Source: row.HarnessID, Cwd: row.Cwd, CreatedAt: now, LastEventAt: now,
			State: act, StateStartedAt: started,
		}
		s.Agents[id] = slot
	}
	setActivity(slot, act, started)
	slot.Label = labelOf(row, w)
}

// setActivity changes the activity only when it differs, and the start time only
// when its kind does.
func setActivity(slot *agent.Slot, act agent.Activity, at time.Time) {
	if slot.State.Equal(act) {
		return
	}
	if slot.State.Kind != act.Kind {
		slot.StateStartedAt = at
	}
	slot.State = act
}

func leave(slot *agent.Slot, now time.Time) {
	if slot.ExitingAt == nil {
		slot.ExitingAt = &now
	}
}

func labelOf(row *AgentRow, w WindowRow) agent.Label {
	if name := agent.DisplaySafe(strings.TrimSpace(w.CustomName)); name != "" {
		return agent.Renamed(name)
	}
	return agent.DeriveLabel(row.HarnessID, row.Cwd)
}

func mergeSubagent(s *agent.Scene, id, parent agent.ID, row *AgentRow, sub *SubagentRow, now time.Time) {
	slot := s.Agents[id]
	switch sub.State {
	case "done", "failed", "stopped":
		if slot != nil {
			leave(slot, now)
		}
		return
	}
	act := agent.IdleActivity()
	if sub.State == "running" {
		act = agent.RunningActivity(ToolOf(sub.Now))
	}
	if slot == nil {
		label := agent.LabelPrefix(row.HarnessID)
		if t := agent.DisplaySafe(sub.Type); t != "" {
			label = agent.JoinLabel(label, t)
		}
		s.Agents[id] = &agent.Slot{
			ID: id, Source: row.HarnessID, Cwd: row.Cwd, Label: agent.PrefixFallback(label),
			State: act, StateStartedAt: now, CreatedAt: now, LastEventAt: now, ParentID: &parent,
		}
		return
	}
	setActivity(slot, act, now)
}
