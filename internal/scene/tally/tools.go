package tally

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"tuios-agent-floor/internal/agent"
)

// maxTools is how many tools Tools names.
const maxTools = 4

// ToolCount is one tool running agents use: the token their labels start with,
// as it stands, the kind that gives its hue, and how many use it.
type ToolCount struct {
	Token string
	Kind  agent.ToolKind
	Count int
}

// Tools is what the running agents of s run, the most used first and then by
// token, at most maxTools. Those walking out count while they still run; one that
// shows no tool, or whose label starts with no letter or digit, does not. The
// kind is the one its first agent by id has: typed, never read off the token,
// since a dispatch shows as "Delegating".
func Tools(s *agent.Scene) []ToolCount {
	var tools []ToolCount
	at := map[string]int{}
	for _, sl := range s.Sorted() {
		token := toolToken(sl)
		if token == "" {
			continue
		}
		i, known := at[token]
		if !known {
			i = len(tools)
			at[token] = i
			tools = append(tools, ToolCount{Token: token, Kind: sl.State.Item.Kind})
		}
		tools[i].Count++
	}
	slices.SortFunc(tools, func(a, b ToolCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Token, b.Token))
	})
	return tools[:min(len(tools), maxTools)]
}

// toolToken is the first run of alphanumerics of the label of the tool sl runs;
// "" where it runs none, has no label, or its label starts with none.
func toolToken(sl *agent.Slot) string {
	item := sl.State.Item
	if sl.State.Kind != agent.ActivityRunning || item == nil || item.Detail == nil {
		return ""
	}
	token := *item.Detail
	if end := strings.IndexFunc(token, func(r rune) bool { return !alphanumeric(r) }); end >= 0 {
		token = token[:end]
	}
	return token
}

// alphanumeric is Rust's char::is_alphanumeric: a letter or a number, or one of
// the marks and symbols Unicode counts as alphabetic, as a vowel sign is.
func alphanumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Other_Alphabetic, r)
}
