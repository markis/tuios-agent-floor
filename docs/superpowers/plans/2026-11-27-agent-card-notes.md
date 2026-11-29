# Agent card: notes from the references

What the reference's card does, what tuios 0.13.3 sends, and the Go names the plan's
tasks build on, with file and line for each. Implementers take values from here
and never re-derive them.

Revisions: the original source at d2b74bb1 (paths under its crates; read only,
never build or run it). tuios at 135eb82 (0.13.3, the
installed one; read with `git -C /home/markis/src/tuios show 135eb82:<path>`,
never the checkout's working tree). tuios-agent-floor at 5487f6e (branch `card`).

## 1. The reference's card (its scene `tooltip.rs`)

| Name | Value | Line |
|---|---|---|
| `DETAIL_CHARS` | 34 (chars there; cells here) | 24 |
| `CARD_PAD` | 1 cell all round | 171 |
| `HEADING_GAP` | 2, the fewest cells between a heading's two runs | 173 |
| `MIN_CARD_W` | 20 cells, an agent card's narrowest | 175 |
| `RULE` | `"─"`, repeated across the content width | 177 |
| `POINTER_GAP` | 2 (pointer to card; this port anchors to the figure, gap 1) | 217 |
| `short_cwd` `MAX` | 30 chars: longer keeps the last 29 behind `…` | 394-406 |

Rows of `agent()` (257-367), verbatim formats:

| Row | Text | Tone |
|---|---|---|
| heading left | `format!("[{prefix:<2}]")` then `format!(" {}", agent.label)` | source hue; Title (bold) |
| heading right | `Suffix::of(agent_id).tail()`, always, flush right | Dim |
| rule | `RULE` × content width | tooltip_dim |
| state | `format!("{} {}", kind.glyph(), kind.word())`, then `" \u{b7} "` and the tool | Rung(kind); Plain; Tool(kind) |
| detail | `format!("  {d}")` for a tool's rest, `format!("?{}", …)` for a reason | Text |
| under | `format!("\u{21b3} under {lead}")`, lead = `FloorNamesakes::of(office).nameplate(parent)` | Dim |
| folder | `format!("\u{25a4} {}", short_cwd(&agent.cwd))` | Dim |
| model | `format!("\u{2605} {model}")` | Dim |
| stats | `format!("\u{25f7} {} \u{b7} {} calls", …)` (session length, calls: not sent by tuios) | Dim |

- The kind is Exiting first, whatever the state (270-278); an Exiting agent shows
  no tool and no detail (283).
- `card()` (115-168): body width = widest Spans row; content width = max(body,
  heading left + HEADING_GAP + right); grid = (content + 2·PAD) wide, at least
  MIN_CARD_W for an agent card, rows + 2·PAD tall; every cell filled with
  `tooltip_bg`; the right run at `PAD + content − cells(right)`; Title bold.
- `place()` (185-214): below the pointer, flipping above at the bottom; right of
  it by POINTER_GAP, flipping left. Width `card.w.min(area.w).max(MIN_CARD_W)`; the
  painter clips what still overflows (widgets/tooltip.rs:184-209).
- `one_line` (display/text.rs:107): `text.split_whitespace().join(" ")`, applied
  before the detail cut (388-390).
- `compact_hms` (neon_sign.rs:36-44): ≥3600 s `"{h}h{m}m"`, ≥60 s `"{m}m"`, else
  `"<1m"`. Go already has it: `text.compactHMS` (internal/scene/text/board.go:344).
- the reference's words (footer.rs:68-75) are "Running", "Requires action", "Idle",
  "Exiting"; the design replaces them with `working`, `needs you`, `idle`,
  `leaving`. Glyphs (footer.rs:45-53) are Go's `text.Running` `●` U+25CF,
  `text.RequiresAction` `◐` U+25D0, `text.Idle` `○` U+25CB, `text.Exiting` `◌`
  U+25CC (internal/scene/text/span.go:44-55).
- The widget casts a drop shadow (widgets/tooltip.rs:207). The design asks for a
  filled box only: no shadow.

### Tests to port

| Reference | Line | Go test | Task |
|---|---|---|---|
| `a_card_lays_its_rows_out_in_padded_cells` | tooltip.rs:505 | `TestACardLaysItsRowsOutInPaddedCells` | 4 |
| `a_details_line_breaks_read_as_spaces` | :534 | `TestDisplayLineJoinsTheLines` (agent) and `TestMergeMakesTheFactsSafe` | 1, 2 |
| `a_subagents_card_names_its_lead_by_its_nameplate` | :619 | `TestASubagentsCardNamesItsLeadAndTask` | 3 |
| `a_subagents_card_counts_its_leads_floor` | :631 | `TestASubagentsCardCountsItsLeadsFloor` | 3 |
| `an_agents_card_is_never_narrower_than_its_minimum` | :642 | `TestACardIsNeverNarrowerThanItsMinimum` | 4 |
| `a_card_flips_off_the_areas_edges` | :656 | `TestACardOpensBesideItsFigureAndFlips` | 4 |
| `both_detail_sources_clip_at_the_one_card_budget` | widgets/tooltip.rs:933 | `TestTheDetailIsCutAtItsBudget` | 3 |

Not ported: the effort and exit-sentinel tests (:466, :479; tuios sends no
effort), the label/pet/mascot/coffee tooltips, the drop shadow test (:846).

## 2. tuios 0.13.3: the wire

`list-agents` row building: internal/session/verb_agents.go:285-306
(`"meta": meta`, `"context": agentContextOf(meta)`, `"subagent_list":
subagentListOut(…)`). A nil context marshals as `null`; an empty list as `[]`.

`context` (internal/session/agent_context.go:22-27), verbatim:

```go
type agentContext struct {
	Tokens  int64 `json:"tokens,omitempty"`
	Window  int64 `json:"window,omitempty"`
	Percent *int  `json:"percent,omitempty"`
	Near    bool  `json:"near"`
}
```

Rules (agent_context.go:31-51; docs/AGENT_STATE.md:2127-2131): percent =
round(min(100, tokens·100/window)) when both are > 0, else the status line's own
`context` meta (`42%`) when it is 0..100; nil when tokens are 0 and there is no
percent; `near` = percent ≥ 80 (`config.SidebarContextWarnAt = 80`,
internal/config/sidebar_agent_row.go:84). Without a window there is no percent and
no near, unless the harness stated the percent.

`subagent_list` rows (internal/session/agent_subagents.go:108-131), verbatim:

```go
type SubagentInfo struct {
	ID string `json:"id"`
	Type string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
	State string `json:"state"`
	StartedAt int64 `json:"started_at"`
	EndedAt   int64 `json:"ended_at,omitempty"`
	Now  string `json:"now,omitempty"`
	Last string `json:"last,omitempty"`
	Tools int `json:"tools,omitempty"`
	Result string `json:"result,omitempty"`
}
```

Times are Unix nanoseconds, `ended_at` 0 (left out) while it runs. `tools` is
0..1000000 (docs/protocol.md report-agent-activity). Strings are one line, likely
secrets masked, 80 bytes for description, now, last and result; at most 16 rows,
at most 8 ended; an ended one stays 1 minute (`done`, `stopped`) or 5 (`failed`)
(docs/AGENT_STATE.md:2171-2194; protocol.md:531-534, 5688-5694).

The docs' example (docs/AGENT_STATE.md:2178-2185), verbatim, for the decode test:

```json
"subagent_list": [
  {"id": "ab34da07d2d63ee3c", "type": "general-purpose", "description": "Research tmux",
   "state": "running", "started_at": 1791610152040873000, "now": "Bash: go test ./...", "tools": 3},
  {"id": "aa84fb4f695c1ee02", "type": "general-purpose", "description": "Audit the rail",
   "state": "done", "started_at": 1791610152338010000, "ended_at": 1791610156228274000,
   "last": "Bash: go vet ./...", "tools": 2, "result": "The rail is fine."}
]
```

`meta` keys tuios feeds itself (docs/AGENT_STATE.md:2091-2093, 2147-2160):
`now` (`Bash: go test ./...`, only while working), `prompt` (first line of the
last prompt), `model`, `cost` (`$1.20`; with `context`, only from the opt-in
status line feed or a protocol pane, 2304-2313), `context` (`42%`),
`context_tokens`, `context_window`, `subagents`. Values are cut to 80 characters
with control characters removed (2106-2107).

The activity stream's `tool` entry carries `tool` and `target` separately; Go
already decodes both (`tuios.Entry`, internal/tuios/wire.go:50-56) and drops
`Target` in `loop.track` (internal/tuios/source.go:454-468).

### How the agents view writes context (internal/app/render_cockpit.go:1539-1580)

```go
switch {
case tokens > 0 && window > 0:
	text = "ctx " + ckTokenCount(tokens) + "/" + ckTokenCount(window)
case tokens > 0:
	text = "ctx " + ckTokenCount(tokens)
case havePct:
	text = "ctx " + strconv.Itoa(int(pct+0.5)) + "%"
default:
	return nil
}
if havePct && pct >= config.SidebarContextWarnAt {
	return []ckSeg{{t: text + " near", fg: l.pal.Warn}}
}

func ckTokenCount(n int64) string {
	switch {
	case n >= 1_000_000:
		m := float64(n) / 1_000_000
		if n%1_000_000 == 0 || m >= 10 {
			return strconv.FormatInt(int64(m), 10) + "M"
		}
		return strconv.FormatFloat(m, 'f', 1, 64) + "M"
	case n >= 1000:
		return strconv.FormatInt(n/1000, 10) + "k"
	}
	return strconv.FormatInt(n, 10)
}
```

The office reads the row's `context` object, not the meta keys: `near` is given,
and `percent` is already an int.

## 3. tuios-agent-floor: the names the slice builds on (5487f6e)

| Name | Where | Note |
|---|---|---|
| `agent.ToolUse{ToolUseID, Detail *string; Kind}`, `Clone`, `Equal` | internal/agent/state.go:91-144 | `Detail` stays the tool's name |
| `agent.Slot` fields, `Clone`, `Equal`, `sameIdentity`, `sameTimes` | state.go:223-300 | `Model *string` exists, set by nobody yet |
| `agent.ClonePtr`, `EqPtr`, `eqTimePtr` | state.go:377-399 | |
| `agent.DisplaySafe`, `StripUnsafe`, `IsTerminalUnsafe`, `Ellipsize`, `MaxFieldChars = 80` | internal/agent/text.go:12-76 | StripUnsafe deletes Cc, so `\t` and `\n` vanish and words join |
| `agent.LabelPrefix`, `JoinLabel`, `PrefixFallback` | text.go:83-95; state.go:171-177 | |
| reflective Clone/Equal test, `fullSlot` | internal/agent/state_test.go:193-326 | every new field must be set in `fullSlot` |
| `tuios.AgentRow`, `SubagentRow` (nolint tagliatelle) | internal/tuios/wire.go:12-39 | |
| `tuios.ToolOf`, `ActivityOf`, `Merge`, `mergePane`, `setActivity`, `labelOf`, `mergeSubagent` | internal/tuios/mapping.go:28-181 | `Cwd` set only at creation; subagent label only at creation |
| `loop.track` | internal/tuios/source.go:454-468 | |
| tests: `row`, `t0 = time.Unix(1000, 0)`, `scene()` | internal/tuios/mapping_test.go:68-74 | `row(…, 0)` gives `StateStartedAt = time.Unix(0, 0)` |
| tests: `newOffice`, `workingOn`, `agentRow`, `o.tool(name)` (sends target `x.go`), `o.entry`, `waitUntil`, `itemOf`, `aRuns` | internal/tuios/source_test.go:60-255 | |
| `text.Span`, `Run`, `Badge`, `Layer{Badges, Bubbles, Signs, Within}`, `Equal`, `Clone`, `cloneRuns` | internal/scene/text/span.go:68-168 | |
| `text.Cells`, `Clusters` | internal/scene/text/cells.go:37-76 | the one width rule |
| `text.SuffixOf`, `Suffix.Tail`, `Nameplate`, `Fit`, `takeSpan`, `span`, `NamesakesOf`, `Namesakes.Nameplate` | internal/scene/text/nameplate.go | |
| `text.LineAt`, `cellOf`, `cellsInside`, `kept`, `LabelGap = 2` | internal/scene/text/line.go | LineAt moves a line that starts before `within` IN; one past the last row shows nothing |
| `text.compactHMS` | internal/scene/text/board.go:344 | `uint64(d / time.Second)` passes gosec there |
| `theme.UIColors`: `LabelRunning`, `LabelOk`, `LabelRequiresAction`, `LabelWarn`, `LabelIdle`, `LabelExiting`, `TooltipBg`, `TooltipTitle`, `TooltipText`, `TooltipDim` | internal/scene/theme/generated.go:108-122 | footer rungs use the four Label inks (internal/scene/footer/footer.go:145-151) |
| `theme.ToolGlowColors.ForKind`, `SourceColors.ByPrefix` (`cc`, `oc` only) | internal/scene/theme/theme.go:22-49 | |
| `figure.Placement{ID, TopLeft, LabelAnchor, Desk, …}` | internal/scene/figure/place.go:39-61 | TopLeft moves 1 px with the breath; LabelAnchor does not |
| `scene.Engine.FigureBounds`, `scene.Frame{Pixels, Layout, Placements, Text}` | internal/scene/engine.go:60-136 | |
| `tui.Frame`, `sameAs`, `held` | internal/tui/app.go:47-74 | compare and copy `Text`; a Layer field rides along |
| `tui.Office.Paint`, `lit`, `highlighted`, `dropGone`, `Point`, `Pick`, `hit` | internal/tui/office.go:96-213 | |
| `tui.hitTest` | internal/tui/hit.go:17-32 | reads `o.hit`, the engine's text: no card |
| `tui.paintText`, `runLine`, `textWriter.line`, `put`, `putPieces`, `rgbColor` | internal/tui/text.go:22-111; flush.go:32 | |
| tui tests: `liveOffice` (clock.Still), `showing`, `goer`, `idleAt` (no Cwd, no label), `officeOf` (16 desks a floor), `threeAtDesks`, `cellOver`, `badgeOf`, `testCols = 140`, `testRows = 43`, `t0 = 2026-01-02 10:00 UTC`, `overPicture`, `onBlank`, `cells`, `neverShown`, `openArea` | internal/tui/{live,notice,pick,text}_test.go | |

## 4. Measured at 5487f6e

From a throwaway program (deleted): `tui.Need()` is 55×24; at 55×23 cells the
ground floor has 1 desk, its `At` (26,29); at 140×42 it has 8, desks 0-3 at
(50,35), (72,35), (50,47), (72,47). Both layouts' `TextArea()` is
`{0 0 65535 65535}`: the text area runs to the coordinate cap where `Inner`
meets the buffer's edge, so a card's area must be cut to the picture's columns
and rows.

## 5. Go hazards

- gosmopolitan runs on tests too: write a Han character as `"漢"`, as
  internal/tui/text_test.go:382 does. Write every card glyph as an escape, as
  span.go does: `↳` `"↳"`, `▤` `"▤"`, `★` `"★"`, `◷` `"◷"`,
  `›` `"›"`, `─` `"─"`, `·` `"·"`, `…` `"…"`, `✓` `"✓"`,
  `✗` `"✗"`, `■` `"■"`.
- tagliatelle has `use-field-name: true`: a json tag must be the camel case of its
  field. `Tokens`/`tokens`, `Window`/`window`, `Percent`/`percent`, `Near`/`near`,
  `Description`, `Last`, `Tools`, `Result`, `Context` all comply.
- gocritic: `agent.Subagent` is about 144 bytes. Take it by pointer in methods
  (`hugeParam`, 80 bytes) and range a `[]Subagent` by index (`rangeValCopy`, 128).
- gocyclo 15: build the card a row per helper.
- goconst: the separator `" · "` is a constant.
- exhaustive: switch over `agent.SubagentState` and `agent.ActivityKind` with
  every case.
- `time.Unix(0, 0).IsZero()` is false: a pane whose `agent_state_at` is 0 has a
  1970 start. A start not after `time.Unix(0, 0)` is unknown.
- Widths are `text.Cells` (or `span`/`takeSpan`), never runes or bytes; a cut
  keeps grapheme clusters whole.
- `agent.DisplaySafe` alone joins words across a tab or a newline and keeps the
  head of a long string: neither suits a command or a folder.
