package tuios

// Error is an error response from the daemon.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error returns "code: message".
func (e *Error) Error() string { return e.Code + ": " + e.Message }

// AgentRow is one row of the list-agents result.
//
//nolint:tagliatelle // tuios names its wire fields in snake_case
type AgentRow struct {
	Session      string            `json:"session"`
	WindowID     string            `json:"window_id"`
	Name         string            `json:"name"`
	State        string            `json:"state"`
	Message      string            `json:"message"`
	BlockedBy    string            `json:"blocked_by"`
	HarnessID    string            `json:"harness_id"`
	Cwd          string            `json:"cwd"`
	AgentStateAt int64             `json:"agent_state_at"`
	Meta         map[string]string `json:"meta"`
	Context      *ContextRow       `json:"context"`
	SubagentList []SubagentRow     `json:"subagent_list"`
}

// ContextRow is how full an agent pane's context window is.
type ContextRow struct {
	Tokens  int64 `json:"tokens"`
	Window  int64 `json:"window"`
	Percent *int  `json:"percent"`
	Near    bool  `json:"near"`
}

// SubagentRow is one subagent of an agent pane.
//
//nolint:tagliatelle // tuios names its wire fields in snake_case
type SubagentRow struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Description string `json:"description"`
	State       string `json:"state"`
	Now         string `json:"now"`
	Last        string `json:"last"`
	Tools       int    `json:"tools"`
	Result      string `json:"result"`
	StartedAt   int64  `json:"started_at"`
	EndedAt     int64  `json:"ended_at"`
}

// WindowRow is one row of the list-windows result.
//
//nolint:tagliatelle // tuios names its wire fields in snake_case
type WindowRow struct {
	WindowID   string `json:"window_id"`
	CustomName string `json:"custom_name"`
	// Host is the machine the window's process runs on, "" for this one.
	Host string `json:"host"`
}

// HostEntry is one machine's entry of the list-host-agents result. A remote
// row carries fewer fields than a list-agents row; the rest stay zero.
type HostEntry struct {
	Host string `json:"host"`
	// Status is the machine's link: up, connecting, reconnecting, unreachable, ...
	Status string `json:"status"`
	// Error and Code say why the machine did not answer this time.
	Error string `json:"error"`
	Code  string `json:"code"`
	// Stale says that Agents are the rows of an earlier answer.
	Stale bool `json:"stale"`
	// Events is how tuios follows the machine: live, polling, or "" while the
	// link is not up.
	Events string     `json:"events"`
	Agents []AgentRow `json:"agents"`
}

// Entry is one entry of an agent pane's activity ring.
type Entry struct {
	Seq    int64  `json:"seq"`
	At     int64  `json:"at"`
	Kind   string `json:"kind"`
	Tool   string `json:"tool"`
	Target string `json:"target"`
}

// Event is one line of the event stream. A gap has no Seq.
//
//nolint:tagliatelle // tuios names its wire fields in snake_case
type Event struct {
	Seq     int64  `json:"seq"`
	BootID  string `json:"boot_id"`
	Type    string `json:"type"`
	Session string `json:"session"`
	Window  string `json:"window"`
	State   string `json:"state"`
	Reason  string `json:"reason"`
	Entry   *Entry `json:"entry"`
}

// Live is the subscribe reply's result: where the stream stands.
//
//nolint:tagliatelle // tuios names its wire fields in snake_case
type Live struct {
	Seq    int64  `json:"seq"`
	BootID string `json:"boot_id"`
}
