package tuios

import (
	"strings"
	"time"

	"tuios-agent-floor/internal/agent"
)

// Pane names the tuios pane a slot stands for. Host is the machine whose daemon
// holds the pane's session, "" for this one.
type Pane struct{ Host, Session, Window string }

// Lists is what the list verbs last returned.
type Lists struct {
	Agents  []AgentRow
	Windows map[string]WindowRow // by window_id
	// Hosts is the rows shown for each other machine.
	Hosts []HostAgents
}

// HostAgents is the agent rows shown for one other machine.
type HostAgents struct {
	Host   string
	Agents []AgentRow
}

// PaneID is the slot id of an agent pane.
func PaneID(window string) agent.ID { return agent.FromParts("tuios", window) }

// HostPaneID is the slot id of an agent pane on another machine: the same
// window id on two machines is two agents.
func HostPaneID(host, window string) agent.ID {
	return agent.FromParts("tuios-host", host+"\x00"+window)
}

// SubagentID is the slot id of one subagent of a pane.
func SubagentID(window, sub string) agent.ID {
	return agent.FromParts("tuios-subagent", window+"\x00"+sub)
}

// ToolOf is the tool a "Tool: target" name shows: the text before the first
// colon, display-safe, as the name, and the text after it, as a display line, the
// target. It is nil when the name is empty.
func ToolOf(name string) *agent.ToolUse {
	head, rest, _ := strings.Cut(name, ":")
	head = agent.DisplaySafe(strings.TrimSpace(head))
	if head == "" {
		return nil
	}
	d := agent.ToolDetailFromName(head)
	return &agent.ToolUse{Detail: new(d.Display()), Kind: agent.ToolKindFromDetail(d), Target: lineOf(rest)}
}

// ToolAt is the tool of an activity entry: ToolOf(tool), its target the entry's
// own as a display line unless that is empty, when the name's own stays.
func ToolAt(tool, target string) *agent.ToolUse {
	t := ToolOf(tool)
	if t == nil {
		return nil
	}
	if line := lineOf(target); line != nil {
		t.Target = line
	}
	return t
}

// lineOf is s as a display line, or nil when that is empty.
func lineOf(s string) *string {
	if line := agent.DisplayLine(s); line != "" {
		return &line
	}
	return nil
}

// ActivityOf is the office's activity for a tuios agent state.
func ActivityOf(state, message, blockedBy string, tool *agent.ToolUse) agent.Activity {
	line := agent.DisplayLine(message)
	switch state {
	case "working":
		return agent.RunningActivity(tool)
	case "needs_input":
		var parts []string
		for _, p := range []string{agent.DisplayLine(blockedBy), line} {
			if p != "" {
				parts = append(parts, p)
			}
		}
		if len(parts) == 0 {
			return agent.RequiresActionActivity(nil)
		}
		return agent.RequiresActionActivity(new(agent.Ellipsize(strings.Join(parts, ": "), agent.MaxFieldChars)))
	case "errored":
		reason := "errored"
		if line != "" {
			reason += ": " + line
		}
		return agent.RequiresActionActivity(new(agent.Ellipsize(reason, agent.MaxFieldChars)))
	}
	return agent.IdleActivity()
}

// Merge brings s.Agents in line with the rows, this machine's and each other
// machine's: it adds, updates and sets leaving the slots of panes and subagents,
// and deletes those whose walk-out is over. It never seats anyone. tools is each
// local pane's tool in flight, as the activity stream told it: an entry, nil
// included, wins over the row's meta "now". It returns the pane of every slot
// still staying.
func Merge(s *agent.Scene, l *Lists, tools map[agent.ID]*agent.ToolUse, now time.Time) map[agent.ID]Pane {
	for id, slot := range s.Agents {
		if slot.ExitingAt != nil && now.Sub(*slot.ExitingAt) >= agent.ExitGrace {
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
	mergeHosts(s, l.Hosts, seen, panes, now)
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

// mergeHosts adds or updates the slot of each other machine's agent pane, and
// notes it in seen and panes. A remote row merges as a local one of a window
// with no custom name: its label is derived, and it has no meta.
func mergeHosts(s *agent.Scene, hosts []HostAgents, seen map[agent.ID]bool, panes map[agent.ID]Pane, now time.Time) {
	for i := range hosts {
		h := &hosts[i]
		for j := range h.Agents {
			row := &h.Agents[j]
			if row.State == "none" {
				continue
			}
			id := HostPaneID(h.Host, row.WindowID)
			seen[id] = true
			panes[id] = Pane{Host: h.Host, Session: row.Session, Window: row.WindowID}
			mergePane(s, id, row, WindowRow{Host: h.Host}, nil, false, now)
		}
	}
}

// mergePane adds or updates a pane's slot. known says the activity stream told of
// the pane's tool in flight (tool, nil for none); until it has, a working pane's
// meta "now" names it. A slot listed again while leaving stays, and may be a new
// session in its pane: it takes all its row says, as a new slot does, and keeps
// only who it is, its Seq, desk, arrival and the time it came, so that its
// figure turns round where it was and in the look it had.
func mergePane(s *agent.Scene, id agent.ID, row *AgentRow, w WindowRow, tool *agent.ToolUse, known bool, now time.Time) {
	if !known && row.State == "working" {
		tool = ToolOf(row.Meta["now"])
	}
	act := ActivityOf(row.State, row.Message, row.BlockedBy, tool)
	started := time.Unix(0, row.AgentStateAt)
	slot := s.Agents[id]
	switch {
	case slot == nil:
		slot = &agent.Slot{ID: id, Seq: s.NextSeq(), CreatedAt: now, LastEventAt: now, State: act, StateStartedAt: started}
		s.Agents[id] = slot
	case slot.ExitingAt != nil:
		slot.State, slot.StateStartedAt = act, started
	default:
		setActivity(slot, act, started)
	}
	slot.ExitingAt = nil
	slot.Source = row.HarnessID
	slot.Label = labelOf(row, w)
	slot.Cwd = row.Cwd
	slot.Host = agent.DisplayLine(w.Host)
	slot.Prompt = lineOf(row.Meta["prompt"])
	slot.Model = lineOf(row.Meta["model"])
	slot.Cost = lineOf(row.Meta["cost"])
	slot.Context = contextOf(row.Context)
	slot.Subagents = subagentsOf(row.SubagentList)
}

func contextOf(c *ContextRow) *agent.ContextUse {
	if c == nil {
		return nil
	}
	u := agent.ContextUse{Tokens: c.Tokens, Window: c.Window, Percent: agent.ClonePtr(c.Percent), Near: c.Near}
	return &u
}

func subagentsOf(rows []SubagentRow) []agent.Subagent {
	if len(rows) == 0 {
		return nil
	}
	out := make([]agent.Subagent, len(rows))
	for i := range rows {
		out[i] = subagentOf(&rows[i])
	}
	return out
}

// subagentOf is a row with its strings made display lines.
func subagentOf(r *SubagentRow) agent.Subagent {
	sub := agent.Subagent{
		ID: agent.DisplayLine(r.ID), Type: agent.DisplayLine(r.Type), Description: agent.DisplayLine(r.Description),
		State: subagentState(r.State), Now: agent.DisplayLine(r.Now), Last: agent.DisplayLine(r.Last),
		Result: agent.DisplayLine(r.Result), Tools: r.Tools, StartedAt: time.Unix(0, r.StartedAt),
	}
	if r.EndedAt > 0 {
		sub.EndedAt = new(time.Unix(0, r.EndedAt))
	}
	return sub
}

func subagentState(s string) agent.SubagentState {
	switch s {
	case "done":
		return agent.SubagentDone
	case "failed":
		return agent.SubagentFailed
	case "stopped":
		return agent.SubagentStopped
	}
	return agent.SubagentRunning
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
			facts := subagentOf(sub)
			slot.Sub = &facts
			leave(slot, now)
		}
		return
	}
	act := agent.IdleActivity()
	if sub.State == "running" {
		act = agent.RunningActivity(ToolOf(sub.Now))
	}
	typ := agent.DisplayLine(sub.Type)
	label := agent.LabelPrefix(row.HarnessID)
	if typ != "" {
		label = agent.JoinLabel(label, typ)
	}
	facts := subagentOf(sub)
	if slot == nil {
		slot = &agent.Slot{
			ID: id, Seq: s.NextSeq(), State: act, StateStartedAt: now, CreatedAt: now,
			LastEventAt: now, ParentID: &parent,
		}
		s.Agents[id] = slot
	} else {
		slot.ExitingAt = nil // running again while leaving: it stays
		setActivity(slot, act, now)
	}
	slot.Source = row.HarnessID
	slot.Cwd = row.Cwd
	slot.Host = hostOf(s, parent)
	slot.Label = agent.PrefixFallback(label)
	slot.Sub = &facts
}

// hostOf is the machine of the slot id, "" for one the scene lacks.
func hostOf(s *agent.Scene, id agent.ID) string {
	if p := s.Agents[id]; p != nil {
		return p.Host
	}
	return ""
}
