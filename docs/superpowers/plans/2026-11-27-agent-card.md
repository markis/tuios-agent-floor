# Agent card Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** When the pointer is over an agent, or Tab has picked one, a card opens beside its figure saying who it is, what it is doing and on what, what you last asked it, where it works, how long it has been in its state, how full its context is, and what its subagents are doing.

**Architecture:** tuios's facts the office drops today (the tool's target, the prompt, model, cost, context, the subagent list) land on `agent.Slot`, made into safe display lines at the merge. Package `text` builds the card's rows from a slot (`CardRows`), lays them out and places them beside the figure inside the text area (`LayCard`), and carries the result as `Layer.Card`. `tui.Office.Paint` builds it for the lit agent every frame; `paintText` writes it last, over badges, bubbles and signs. The hit test never sees it.

**Tech Stack:** Go 1.27.4, module `tuios-agent-floor`, tcell v3; no new dependencies.

**Spec:** `docs/superpowers/specs/2026-11-27-agent-card-design.md`. Reference values, wire shapes, Go names and hazards cited below as "notes §N" are in `docs/superpowers/plans/2026-11-27-agent-card-notes.md`. Executors read all three.

## Global Constraints

- The project is `/home/markis/src/tuios-agent-floor`, branch `card`. Never switch branches in this tree. The original source and the earlier office are read-only; tuios is read only at 135eb82 (`git -C /home/markis/src/tuios show 135eb82:<path>`).
- Never build, install or run Rust, cargo, or any part of the original source. Put this line in every subagent's instructions, reviewers' included.
- No test or agent contacts the owner's live tuios daemon or socket (anything under `/run/user/1000/tuios`, `$TUIOS_SOCKET`), reads their Claude files, or touches their tmux. The existing scratch-daemon e2e test is the only thing that runs tuios.
- `.golangci.yml` belongs to the owner and is never edited. `golangci-lint run ./...` (v2.15.0) reports 0 issues at every commit; a `//nolint` only as one line naming the linter with a true reason, listed in the task report. misspell is US: no British spellings in identifiers or comments ("colour", "centre", "behaviour", "grey"). Formatting is gofumpt and goimports with module path `tuios-agent-floor`.
- Gate before each commit and at the end, all clean: `gofmt -l .` prints nothing; `go vet ./...`; `golangci-lint run ./...` 0 issues; `go mod tidy -diff` prints nothing; `go test -race -count=1 ./...` passes.
- Commit subjects in the repo's style (`feat:`, `fix:`, `test:`, `docs:`), each message ending with exactly these two lines:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
  `Claude-Session: https://claude.ai/code/session_01KKmoJtJ6wM75fCnBQ7q5fi`
- Nothing under `internal/scene` imports tcell or calls `time.Now`; every time arrives as an argument. `internal/agent` imports neither `internal/scene`, `internal/tui` nor `internal/tuios`.
- No change to tuios, to the scene picture (pixels), to `cmd/snap`, or under `internal/refimg/testdata`. Wire fields come from tuios 0.13.3's docs and source (notes §2), never the newer checkout.
- Slice-specific: every agent string (prompt, model, cost, target, reason, subagent strings) is made a display line with `agent.DisplayLine` at the merge; the card strips again with `agent.StripUnsafe` and cuts by cells (`text.Cells`, whole grapheme clusters), never by runes or bytes. Non-Latin test text and card glyphs are written as `\u` escapes (notes §5).
- Slice-specific: a ported test carries a comment naming its reference (`// tooltip.rs:505 a_card_lays_its_rows_out_in_padded_cells`); a constant from the reference names its line.

## Review Focus

1. **A card at the pane's edge or in a small split** (figure by the right edge or the bottom, a pane at `Need()` 55×24, an area under 20 cells wide or shorter than the card). It flips left, shifts up, sheds rows in the design's order, is cut to the area, and never covers the footer row or draws past the pane. Tests in Tasks 4 and 5.
2. **Hostile agent text** (escape sequences, tabs, newlines, bidi controls, wide CJK, 80-char strings in a prompt, target, reason, folder or subagent string). Nothing reaches a cell raw, words stay apart, a cut ends in `…` and never splits a wide cluster. Tests in Tasks 1, 2, 3, 4 and 5.
3. **A click on a cell the card covers.** It goes to the figure under it, the lit agent's own included. Tests in Task 5.
4. **Times tuios does not give or gives oddly** (`agent_state_at` 0, a start in the future, a subagent with no `started_at`). The stats never say "493000h": the time is left out or reads `<1m`. Test in Task 3.
5. **A subagent list in flux** (sixteen subagents, ended ones aging off, a subagent whose type arrives late, a lead that left). At most four rows then `+N more`, running first; the lead's card keeps a finished one's result; the label catches up; no `under` row once the lead is gone. Tests in Tasks 2 and 3.

## Decisions this plan makes (beyond the design)

1. The heading's left is the agent's label, its right the suffix `text.SuffixOf(id).Tail()` always, as the reference does (tooltip.rs:308), whether or not a namesake shares the label.
2. The harness tag is the reference's `[cc]`: `fmt.Sprintf("[%-2s]", agent.LabelPrefix(s.Source))` in `th.Source.ByPrefix`'s hue, else `TooltipText`. The footer writes no harness tag, so the reference is the only model.
3. Shedding goes past the design's six: subagents, stats, model, folder, prompt, task, then under, then detail. A part sheds whole: the subagent block goes with its `+N more` row.
4. `agent.DisplayLine` is the reference's `one_line` before `DisplaySafe`: a tab or line break reads as a space instead of joining words. A reason empty once made a display line counts as none.
5. The folder is `agent.StripUnsafe`d and keeps its tail (the reference's `short_cwd`); `DisplaySafe`'s 80-char cap would keep the head.
6. A subagent's own slot carries its tuios row as `Slot.Sub` (task, tool count, start), rather than reusing `ToolCallCount`.
7. The anchor's head row is `LabelAnchor.Y / 2`, which the breath does not move, so the card does not bob. Gap 1 cell. When neither side of the figure has room, the card is pressed against the area's right edge (inside it), over the figure.
8. Budgets in cells: detail 34 (the reference's 34 chars), tool name 16, subagent type 16, folder 30, lead's nameplate 34; the card is at most 44 cells wide (inner 42), every row cut to that.
9. A start not after the Unix epoch (`agent_state_at` 0) is unknown and the time is left out; a start in the future reads `<1m`. A leaving agent's time is since `ExitingAt`.
10. Small words: a subagent's task row leads with `› ` like a pane's prompt (both are what it was asked); a running subagent with an empty `now` shows its `last`; subagent glyphs `●` running (`LabelRunning`), `✓` done (`LabelOk`), `✗` failed (`LabelRequiresAction`), `■` stopped (`TooltipDim`); the stats say `1 tool` / `7 tools`.
11. The card is `text.Layer.Card`, so `Frame.sameAs` and `held` cover it unchanged. No drop shadow (the reference's widget casts one; the design asks for a filled box). Under `p` the card's time holds with the frame's instant, like everything else drawn.

## File Structure

| Path | Responsibility |
|---|---|
| `internal/agent/facts.go` (new) | `ContextUse`, `SubagentState`, `Subagent` (Task 1) |
| `internal/agent/state.go` | `ToolUse.Target`; `Slot.Prompt`, `Cost`, `Context`, `Subagents`, `Sub`; `Clone`, `Equal` (Task 1) |
| `internal/agent/text.go` | `DisplayLine` (Task 1) |
| `internal/tuios/wire.go` | `AgentRow.Context`, `ContextRow`, `SubagentRow`'s new fields (Task 2) |
| `internal/tuios/mapping.go` | targets, pane facts, subagent facts, the folded-in fixes (Task 2) |
| `internal/tuios/source.go` | `track` keeps the entry's target (Task 2) |
| `internal/scene/text/card.go` (new) | `CardSpan`, `CardPart`, `CardRow`, `CardRows`: what a card says (Task 3) |
| `internal/scene/text/cardbox.go` (new) | `Card`, `CardAnchor`, `FigureAnchor`, `CardArea`, `LayCard`: shedding, cutting, placing (Task 4) |
| `internal/scene/text/span.go` | `Layer.Card`, `Equal`, `Clone` (Task 4) |
| `internal/tui/office.go`, `internal/tui/text.go` | the card of the lit agent; written last (Task 5) |
| `README.md` | a sentence about the card (Task 6) |

---

### Task 1: What an agent carries beyond its state

**Files:**
- Create: `internal/agent/facts.go`, `internal/agent/facts_test.go`
- Modify: `internal/agent/state.go` (`ToolUse`, `Slot`, `Clone`, `Equal`), `internal/agent/text.go` (`DisplayLine`)
- Test: `internal/agent/state_test.go` (`fullSlot`), `internal/agent/text_test.go`

**Interfaces:**
- Produces (package `agent`):
  - `ToolUse` gains `Target *string` (what the tool works on, a display line; nil for none), covered by `Clone` and `Equal`.
  - `type ContextUse struct { Tokens, Window int64; Percent *int; Near bool }` (0 and nil for not stated); `func (c ContextUse) Clone() ContextUse`; `func (c ContextUse) Equal(o ContextUse) bool` (follows `Percent`).
  - `type SubagentState uint8` with `SubagentRunning` (the zero, also any state this office does not know), `SubagentDone`, `SubagentFailed`, `SubagentStopped`.
  - `type Subagent struct { ID, Type, Description string; State SubagentState; Now, Last, Result string; Tools int; StartedAt time.Time; EndedAt *time.Time }`: one row of a pane's `subagent_list` (notes §2), strings display lines with `""` for none (tuios's own plain strings), `EndedAt` nil while it runs. `func (s *Subagent) Clone() Subagent`; `func (s *Subagent) Equal(o *Subagent) bool` (times as instants). Pointer receivers and index loops (notes §5).
  - `Slot` gains, after `LastUsage`: `Prompt *string` (a pane's last prompt's first line), `Cost *string` (a pane's cost as its feed spells it), `Context *ContextUse`, `Subagents []Subagent` (a pane's list, tuios's order; nil for none), `Sub *Subagent` (a subagent slot's own row; nil for a pane). `Clone` deep-copies them; `Equal` compares them (`EqPtr`, `ContextUse.Equal`, an index loop over `Subagents`, `Subagent.Equal` for `Sub`).
  - `func DisplayLine(s string) string`: every white space character (`unicode.IsSpace`) read as a space, then `StripUnsafe`, then each run of spaces one space and the ends trimmed, then capped at `MaxFieldChars` chars by `Ellipsize`.

- [ ] **Step 1: Write the failing tests.**
  - `fullSlot` (state_test.go) sets every new field non-nil and non-zero: its `ToolUse` gets `Target: str("x.go")`; `Prompt`, `Cost` set; `Context: &ContextUse{Tokens: 1, Window: 2, Percent: &pct, Near: true}`; `Subagents` one `Subagent` with every string set, `State: SubagentFailed`, `Tools: 1`, `StartedAt: t`, `EndedAt: &end`; `Sub` another such. `TestCloneSharesNoMemoryAndEqualSeesEveryField` then proves Clone and Equal cover them.
  - `TestDisplayLineJoinsTheLines` (tooltip.rs:534 a_details_line_breaks_read_as_spaces): `"cd crates\ncargo\ttest"` → `"cd crates cargo test"`; `"allow\r\nthis"` → `"allow this"`; `"  a  "` → `"a"`; `"a \x1b b"` → `"a b"`; `"a\x1b[31mb"` → `"a[31mb"`; `"‮evil"` → `"evil"`; `" \t\n"` → `""`; 100 `x` → 80 `x` and `"…"`.
  - `TestSubagentsCompareTimesAsInstants` (facts_test.go): equal `Subagent`s whose `StartedAt` is one instant in UTC and in `time.FixedZone("x", 3600)` are `Equal`; `EndedAt` nil against set is not; `Clone`'s `EndedAt` is another pointer.
  - `TestAContextUseFollowsItsPercent`: `{Percent: nil}` against `{Percent: &zero}` not `Equal`; two `&61`s at different addresses `Equal`; `Clone`'s `Percent` another pointer.
- [ ] **Step 2: Run `go test ./internal/agent/`.** Expected: FAIL (undefined: `ContextUse`).
- [ ] **Step 3: Implement** `facts.go`, the `Slot` and `ToolUse` fields with their `Clone`/`Equal` (a `sameFacts` helper beside `sameTimes` keeps `Equal` readable), and `DisplayLine`.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/agent/ ./internal/tuios/ ./internal/scene/...`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: an agent carries what tuios tells beyond its state`.

### Task 2: The facts from tuios

**Files:**
- Modify: `internal/tuios/wire.go`, `internal/tuios/mapping.go`, `internal/tuios/source.go` (`track`)
- Test: `internal/tuios/mapping_test.go`, `internal/tuios/source_test.go`

**Interfaces:**
- Consumes: Task 1's `ToolUse.Target`, `Slot.Prompt`/`Cost`/`Context`/`Subagents`/`Sub`, `ContextUse`, `Subagent`, `SubagentState`, `DisplayLine`.
- Produces (package `tuios`):
  - `AgentRow` gains `Context *ContextRow \`json:"context"\``; `type ContextRow struct { Tokens int64 \`json:"tokens"\`; Window int64 \`json:"window"\`; Percent *int \`json:"percent"\`; Near bool \`json:"near"\` }` (notes §2). `SubagentRow` gains `Description string \`json:"description"\``, `Last string \`json:"last"\``, `Tools int \`json:"tools"\``, `Result string \`json:"result"\``.
  - `ToolOf(name string) *agent.ToolUse` also sets `Target`: the text after the first `:`, made a display line, nil when empty.
  - `func ToolAt(tool, target string) *agent.ToolUse`: `ToolOf(tool)` (nil stays nil) with `Target` the entry's target made a display line; an empty one leaves the name's own.
  - `ActivityOf` (same signature): each of `blockedBy` and `message` made a display line and dropped when empty, the kept ones joined by `": "` and capped with `agent.Ellipsize(…, agent.MaxFieldChars)`; none kept is a nil reason. `errored` is `"errored"`, plus `": " + line` when the message's line is not empty.
  - `mergePane` refreshes, on every merge, `Cwd` (folded fix), `Prompt`, `Model`, `Cost` (from `Meta["prompt"]`, `["model"]`, `["cost"]`, each a display line, nil when empty), `Context` (a copy of the row's, nil for nil) and `Subagents` (each row made safe, nil for none).
  - `mergeSubagent` refreshes, on every merge, `Cwd`, `Label` (`PrefixFallback` of the prefix joined to the safe type, the prefix alone without one: a type that arrives late relabels it, folded fix) and `Sub` (its own row made safe).
  - `loop.track` sets `l.tools[id] = ToolAt(ev.Entry.Tool, ev.Entry.Target)`.
  - unexported helpers the tests do not name are the implementer's (`lineOf`, `subagentOf`, `subagentState`, …); `subagentState` maps `"done"`, `"failed"`, `"stopped"`, anything else `SubagentRunning`; times are `time.Unix(0, ns)`, `EndedAt` set only when `ended_at > 0`.

- [ ] **Step 1: Write the failing tests** (mapping_test.go unless named).
  - `TestToolOf` gains a target column: `"Bash: go test ./..."` → `Bash`/`"go test ./..."`; `"Agent"` → nil target; `"Read:   "` → `Read`, nil target; `"Bash: a\tb\x1b[2J"` → `"a b[2J"`.
  - `TestToolAt`: `("Bash", "go test ./...")` → detail `"Bash"`, kind `ToolBash`, target `"go test ./..."`; `("Bash: ls", "")` → `"ls"`; `("Read", " \n ")` → nil target; `("", "x.go")` → nil; `("Edit", "a‮b")` → `"ab"`.
  - `TestActivityOf` gains rows: `needs_input` with message `"  \t"` → nil reason; message `"\x1b"` → nil; blocked `"approval"`, message `" "` → `"approval"`; `errored` with message `"\n"` → `"errored"`; message `"allow\nthis"` → `"allow this"`. Its existing rows keep passing.
  - `TestMergeCarriesThePanesFacts`: `row("a", "working", 5e17)` with `Meta{"prompt": "fix the flaky test", "model": "opus", "cost": "$1.20"}` and `Context: &ContextRow{Tokens: 612000, Window: 1000000, Percent: &61}`: the slot's `Prompt`, `Model`, `Cost` are those, `Context` equals `{612000, 1000000, &61, false}` and is not the row's pointer; merged again with prompt `"next"`: `Prompt` is `"next"`; merged with no meta and no context: all four nil.
  - `TestMergeRefreshesTheFolder`: a pane with one running subagent merged with `Cwd "/a"`, then `"/b"`: both slots' `Cwd` are `"/b"`.
  - `TestMergeKeepsTheSubagentList` (notes §2's example rows): the pane's `Subagents` equal `[{ID: "ab34da07d2d63ee3c", Type: "general-purpose", Description: "Research tmux", State: SubagentRunning, Now: "Bash: go test ./...", Tools: 3, StartedAt: time.Unix(0, 1791610152040873000)}, {ID: "aa84fb4f695c1ee02", …, Description: "Audit the rail", State: SubagentDone, Last: "Bash: go vet ./...", Tools: 2, Result: "The rail is fine.", StartedAt: …338010000, EndedAt: &…6228274000}]` by `Subagent.Equal`; the running one's slot has `Sub` equal to the first, `State.Item` detail `"Bash"`, target `"go test ./..."`; the done one has no slot.
  - `TestMergeRelabelsASubagentWhoseTypeArrivesLate`: a running subagent merged with type `""` is labeled `"cc"`; merged again with `"Explore"`: `agent.JoinLabel("cc", "Explore")`, provenance `ProvPrefixFallback`.
  - `TestMergeMakesTheFactsSafe` (Review Focus 2): prompt `"fix\tthe\nbug\x1b[2J"` → `"fix the bug[2J"`; model `"op‮us"` → `"opus"`; cost `"$1\x07.20"` → `"$1.20"`; a subagent's description `"a\nb"` → `"a b"`, result `"r⁦x"` → `"rx"`, now `"Bash: go\ttest"` → its slot's target `"go test"`.
  - `TestARowDecodesContextAndSubagentFields`: `json.Unmarshal` of `{"window_id":"w","state":"working","context":{"tokens":612000,"window":1000000,"percent":61,"near":false},"subagent_list":[…notes §2's two rows…]}` into `AgentRow`: `Context` is `{612000, 1000000, &61, false}`; the second row's `EndedAt` 1791610156228274000, `Last`, `Tools` 2, `Result` as given. `"context":null` → nil; `{"tokens":612000,"near":false}` → `Window` 0, `Percent` nil.
  - `TestAToolEntryCarriesItsTarget` (source_test.go): `newOffice(t, workingOn("S1", "a", "Bash: go test ./..."))`; a's target is `"go test ./..."` (from meta); `o.tool("Edit")` (target `x.go`): wait until a's item is `Edit` with target `"x.go"`; an entry `{"seq": 2, "at": 2, "kind": "tool", "tool": "Bash: ls", "target": ""}`: target `"ls"`.
- [ ] **Step 2: Run `go test ./internal/tuios/`.** Expected: FAIL (undefined: `ToolAt`).
- [ ] **Step 3: Implement** the wire fields, `ToolOf`'s target, `ToolAt`, `ActivityOf`'s change, the pane and subagent facts, and `track`.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/tuios/`.** Expected: PASS, the e2e test included.
- [ ] **Step 5: Gate and commit** `feat: the office keeps the tool's target, the prompt, context and subagents`.

### Task 3: What a card says

**Files:**
- Create: `internal/scene/text/card.go`, `internal/scene/text/card_test.go`

**Interfaces:**
- Consumes: Tasks 1-2's slot fields; `SuffixOf`, `Suffix.Tail`, `NamesakesOf`, `Namesakes.Nameplate`, `Nameplate.Fit`, `takeSpan`, `span`, `Cells`, `compactHMS`, `Running`/`RequiresAction`/`Idle`/`Exiting` `.Glyph()`; `theme.Theme.UI`, `ToolGlow.ForKind`, `Source.ByPrefix`.
- Produces (package `text`):
  - `type CardSpan struct { Text string; Ink pix.RGB; Bold bool }`.
  - `type CardPart uint8`: `PartHeading`, `PartRule`, `PartState`, `PartDetail`, `PartUnder`, `PartTask`, `PartPrompt`, `PartFolder`, `PartModel`, `PartStats`, `PartSubagents`.
  - `type CardRow struct { Part CardPart; Left []CardSpan; Right *CardSpan }`: `Left` from the card's left; `Right` flush with its right edge (the heading's suffix only).
  - `func CardRows(s *agent.Slot, office *agent.Scene, th *theme.Theme, now time.Time) []CardRow`: the rows top to bottom, each only when it has something to say, every agent string `agent.StripUnsafe`d then cut. `office` is the whole office (the lead may be on another floor).
  - constants: `cardDetailCells = 34` (tooltip.rs:24), `cardToolCells = 16`, `cardTypeCells = 16`, `cardFolderCells = 30` (tooltip.rs:395), `cardUnderCells = 34`, `cardSubagentRows = 4`, `cardSep = " · "`.
  - `func ellipsized(s string, cells int) string`: `s` when its `span` fits, else the longest whole-cluster start of `span` at most `cells-1` (`takeSpan`) and `"…"`. `func shortFolder(cwd string) string`: a `span` up to 30 kept, else `"…"` and the longest whole-cluster tail of `span` at most 29. `func ctxCount(n int64) string`: the agents view's `ckTokenCount` (notes §2).
  - Rows (inks: notes §1's tones, `normal` theme in tests):
    - Heading: `Left` `{"[%-2s]" of LabelPrefix, source hue else TooltipText}`, `{" " + label, TooltipTitle, Bold}`; `Right` `{SuffixOf(id).Tail(), TooltipDim}`.
    - Rule: no spans.
    - State: leaving (`ExitingAt` set) `"◌ leaving"` LabelExiting; else Running `"● working"` LabelRunning, RequiresAction `"◐ needs you"` LabelRequiresAction, Idle `"○ idle"` LabelIdle. A running item with a non-empty `Detail` adds `{cardSep, TooltipDim}` and `{ellipsized(detail, 16), ToolGlow.ForKind(Item.Kind)}`. Never a tool when leaving.
    - Detail (never when leaving): a running item's non-empty `Target` → `"  " + ellipsized(target, 34)`; a RequiresAction reason not blank → `"  ?" + ellipsized(reason, 34)`; TooltipText.
    - Under: `ParentID` set and the lead in `office` → `"↳ under " + nameplate.Fit(34)`, the lead named among the office's agents on its floor (`Desk.Floor` equal; those with no desk when it has none); TooltipDim.
    - Task: `Sub` with a description → `"› " + description`; TooltipText.
    - Prompt: no `ParentID`, `Prompt` not empty → `"› " + prompt`; TooltipText.
    - Folder: `Cwd` not empty and not `UnknownCwd` → `"▤ " + shortFolder(StripUnsafe(cwd))`; TooltipDim.
    - Model: not empty → `"★ " + model`; TooltipDim.
    - Stats: `{"◷ ", TooltipDim}`, then the present parts with `{cardSep, TooltipDim}` between: the time `compactHMS(secs) + " " + word` (from `ExitingAt` when leaving, else a subagent's `Sub.StartedAt`, else `StateStartedAt`; left out when that start is not after `time.Unix(0, 0)`; a future start is 0 s); for a pane its context (`ctx T/W` with both, `ctx T` with tokens, `ctx P%` with a percent alone, plus `" near"` and LabelWarn when `Near`, else TooltipDim; none for nil or nothing stated); its cost when not empty; for a subagent `Sub.Tools` above 0 as `"1 tool"` or `"N tools"`. No row with no part.
    - Subagents (a pane with a list): running ones in list order, then the rest by `EndedAt` latest first (nil last, stable); the first four as `{glyph, ink}` (decision 10), `{" " + ellipsized(type, 16), TooltipText}` when a type, `{" " + on, TooltipDim}` when `on` is not empty (running: `Now`, else `Last`; ended: `Result`); then `{"+N more", TooltipDim}` past four. All `PartSubagents`.
  - Keep each function under gocyclo 15: one helper per row.

- [ ] **Step 1: Write the failing tests.** `now = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)`; `rowsText(rows)` is each row's `Left` texts joined, plus `"|" + Right.Text` when set, and `"-"` for a rule. The fixture `paneSlot()`: id `agent.FromParts("tuios", "w1")`, source `claude-code`, cwd `/home/u/src/api`, label `CwdDerived("cc·api")`, Running `{Detail: "Bash", Target: "go test ./...", Kind: ToolBash}`, `StateStartedAt = now - 4m10s`, desk {0,0}, prompt `"fix the flaky test"`, model `"opus"`, cost `"$1.20"`, context `{612000, 1000000, &61, false}`.
  - `TestAPanesCardSaysWhatItIsOn`: `rowsText` is `["[cc] cc·api|" + SuffixOf(id).Tail(), "-", "● working · Bash", "  go test ./...", "› fix the flaky test", "▤ /home/u/src/api", "★ opus", "◷ 4m working · ctx 612k/1M · $1.20"]`; parts `[Heading, Rule, State, Detail, Prompt, Folder, Model, Stats]`; the tag's ink `Source.ClaudeCode`, the title `TooltipTitle` and bold, the suffix `TooltipDim`, the state word `LabelRunning`, the tool `ToolGlow.Bash`. Source `codex`: tag `"[cx]"` in `TooltipText`.
  - `TestTheStateRowNamesEachState`: Idle → `"○ idle"`, no detail; RequiresAction `"approval: Allow Bash?"` → `"◐ needs you"` in LabelRequiresAction and `"  ?approval: Allow Bash?"`; reason `"   "` → no detail row; `ExitingAt = now - 2s` while running with a target → `"◌ leaving"` in LabelExiting, no detail row, stats `"◷ <1m leaving · ctx 612k/1M · $1.20"`; Running with a nil item → `"● working"`.
  - `TestTheDetailIsCutAtItsBudget` (widgets/tooltip.rs:933): `payload` = `a`..`z` then `A`..`Z`: a target of it → `"  " + payload[:33] + "…"`; a reason of it → `"  ?" + payload[:33] + "…"`; a target of 20 × `"漢"` → `"  " + 16 × "漢" + "…"`.
  - `TestASubagentsCardNamesItsLeadAndTask` (tooltip.rs:619): office with the lead (`paneSlot()`), a namesake `cc·api` pane at floor 0 desk 1, and a subagent (id `agent.FromParts("tuios-subagent", "w1\x00ab34")`, label `PrefixFallback("cc·general-purpose")`, `ParentID` the lead, same cwd, Running `{Bash, "go vet ./...", ToolBash}`, `StateStartedAt = now - 10s`, `Prompt` `"x"`, `Sub` `{Type: "general-purpose", Description: "Research tmux", Tools: 7, StartedAt: now - 2m5s}`): rows `["[cc] cc·general-purpose|" + tail, "-", "● working · Bash", "  go vet ./...", "↳ under " + NamesakesOf(floor 0).Nameplate(lead).String(), "› Research tmux", "▤ /home/u/src/api", "◷ 2m working · 7 tools"]` (no prompt row, no model row).
  - `TestASubagentsCardCountsItsLeadsFloor` (tooltip.rs:631): the namesake at floor 1: `"↳ under cc·api"`.
  - `TestNoUnderRowOnceTheLeadIsGone`: `ParentID` names an id not in `office`: no `PartUnder` row.
  - `TestTheLeadsCardListsItsSubagents` (Review Focus 5): `Subagents` in list order A running `{Type "Explore", Now "Bash: go test"}`, B done `{"general-purpose", Result "The rail is fine.", EndedAt now-50s}`, C failed `{"general-purpose", Result "boom", EndedAt now-10s}`, D running `{"Plan", Last "Read: x.go"}`, E stopped `{"Explore", EndedAt now-30s}`, F done `{"Plan", EndedAt now-55s}`: the rows after stats are `["● Explore Bash: go test", "● Plan Read: x.go", "✗ general-purpose boom", "■ Explore", "+2 more"]`, glyph inks LabelRunning, LabelRunning, LabelRequiresAction, TooltipDim. With B alone: `["✓ general-purpose The rail is fine."]`, glyph LabelOk, no `+N more`.
  - `TestTheStatsSayContextAsTheAgentsViewDoes`: contexts `{Tokens 612000}` → part `"ctx 612k"`; `{Percent &42}` → `"ctx 42%"`; `{851000, 1000000, &85, true}` → a span `"ctx 851k/1M near"` in LabelWarn; `{}` and nil → no ctx part. `ctxCount`: 940 → `"940"`, 1000 → `"1k"`, 61000 → `"61k"`, 612345 → `"612k"`, 1000000 → `"1M"`, 1200000 → `"1.2M"`, 12500000 → `"12M"`.
  - `TestTheStatsLeaveOutATimeTuiosDidNotGive` (Review Focus 4): an idle slot with only `StateStartedAt = time.Unix(0, 0)` has no stats row, nor with a zero one; `now + 1m` → `"◷ <1m idle"`; `now - 3h5m` → `"◷ 3h5m idle"`; a subagent with a zero `Sub.StartedAt` and `StateStartedAt = now - 90s` → `"◷ 1m working"`.
  - `TestTheFolderKeepsItsTail`: cwd `"/home/u/" + 40 × "d" + "/api"` → `"▤ …" + last 29 chars`; `shortFolder` of a 30-char path is the path; cwd `""` or `UnknownCwd` → no folder row; cwd `"/x/\x1b[31my"` → `"▤ /x/[31my"`.
  - `TestNoAgentTextReachesACardRaw` (Review Focus 2): a slot built raw (no merge) with prompt `"a\x07b"`, model `"op‮us"`, a target `"go\ttest"`, a subagent result `"\x1b[2Jdone"`: no span's text holds a rune where `agent.IsTerminalUnsafe`; the prompt row is `"› ab"`.
  - `TestEveryCardGlyphTakesOneCell`: `Cells` of each of notes §5's glyphs is 1.
  - `TestAnEmptyModelOrCostIsLeftOut`: model `""` → no model row; cost `""` → stats without a cost part.
- [ ] **Step 2: Run `go test ./internal/scene/text/ -run 'Card|State|Detail|Subagent|Under|Stats|Folder|Glyph|Empty'`.** Expected: FAIL (undefined: `CardRows`).
- [ ] **Step 3: Implement `card.go`.**
- [ ] **Step 4: Run `go test -race -count=1 ./internal/scene/text/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: what an agent's card says`.

### Task 4: The card laid out beside its figure

**Files:**
- Create: `internal/scene/text/cardbox.go`, `internal/scene/text/cardbox_test.go`
- Modify: `internal/scene/text/span.go` (`Layer.Card`, `Equal`, `Clone`, the Layer's doc order)
- Test: `internal/scene/text/span_test.go`

**Interfaces:**
- Consumes: Task 3's `CardRow`, `CardSpan`, `CardPart`; `cellsInside`, `span`, `takeSpan`, `Cells`; `layout.Bounds`, `layout.CellRows`.
- Produces (package `text`):
  - constants: `cardPad = 1` (tooltip.rs:171), `cardHeadingGap = 2` (:173), `MinCardCells = 20` (:175), `maxCardInner = 42`, `cardGap = 1`, `cardRule = "─"` (:177); `var shedOrder = [...]CardPart{PartSubagents, PartStats, PartModel, PartFolder, PartPrompt, PartTask, PartUnder, PartDetail}`.
  - `type CardAnchor struct { Left, Right, Head int }`: a figure's columns `[Left, Right)` and its head's cell row. `func FigureAnchor(bounds image.Rectangle, label layout.Point) CardAnchor`: `{bounds.Min.X, bounds.Max.X, max(label.Y, 0) / layout.CellRows}`.
  - `func CardArea(within layout.Bounds, cols, rows int) image.Rectangle`: the cells wholly inside `within` (`cellsInside`) and inside `[0, cols) × [0, rows)`.
  - `type Card struct { At image.Point; W int; Lines [][]CardSpan; Bg pix.RGB }`: `At` the cell of its top-left (column, row); each line exactly `W` cells, padding included. `func (c *Card) Equal(o *Card) bool` (nil-safe both ways); `func (c *Card) Clone() *Card` (nil clones to nil; lines share nothing).
  - `func LayCard(rows []CardRow, at CardAnchor, area image.Rectangle, th *theme.Theme) Card`, in this order:
    ```text
    shed:   for each part p in shedOrder, while len(rows)+2*cardPad > area.Dy(): drop every row of part p
    width:  natural = max over rows of cells(Left) (+ cardHeadingGap + cells(Right) for a heading); rules count 0
            W = max(min(natural, maxCardInner) + 2*cardPad, MinCardCells)
            if area.Dx() >= MinCardCells { W = min(W, area.Dx()) }
    lines:  inner = W - 2*cardPad; a blank line of W spaces above and below; each row " " + cut + fill + " ":
            cut(Left, b): Left whole when its cells fit b; else its first b-1 cells by whole clusters (takeSpan),
                  each in its span's ink and bold, then "…" in the ink and bold of the span the cut fell in
            body: cut(Left, inner), then spaces to inner
            heading: cut(Left, inner - cardHeadingGap - cells(Right)), spaces, Right
            rule: cardRule x inner in TooltipDim
            spaces carry TooltipText; Bg = th.UI.TooltipBg
    x:      right = at.Right + cardGap; left = at.Left - cardGap - W
            x = right if right+W <= area.Max.X, else left if left >= area.Min.X, else max(area.Min.X, area.Max.X-W)
    y:      y = max(min(at.Head, area.Max.Y - H), area.Min.Y), H = len(lines)
    ```
  - `Layer` gains `Card *Card` (nil for none), painted last: `Equal` compares it, `Clone` deep-copies it.

- [ ] **Step 1: Write the failing tests** (cardbox_test.go). `box` is `[Heading{Left: [{"ab", TooltipTitle, Bold}], Right: {"z", TooltipDim}}, Rule, {State, [{"0123456789", TooltipText}]}]`; `area80 = image.Rect(0, 0, 80, 24)`; `lineText(line)` joins a line's texts.
  - `TestACardLaysItsRowsOutInPaddedCells` (tooltip.rs:505): `LayCard(box, {10, 18, 5}, area80, normal)`: `W == 20`, five lines `[20 spaces, " ab" + 15 spaces + "z ", " " + 18 × "─" + " ", " 0123456789" + 9 spaces, 20 spaces]`; every line's `Cells` is 20; `Bg == TooltipBg`; the `"ab"` span bold; the rule `TooltipDim`.
  - `TestACardIsNeverNarrowerThanItsMinimum` (:642): one row `"hi"` → `W == 20`.
  - `TestACardIsAtMost44CellsWide`: a row of 60 `x` → `W == 44`, that line `" " + 41 × "x" + "…" + " "`.
  - `TestACardOpensBesideItsFigureAndFlips` (:656, re-anchored to the figure): `box` in `area80` at `{10, 18, 5}` → `At == (19, 5)`; at `{60, 68, 5}` → `At.X == 39`; in `image.Rect(0, 0, 30, 24)` at `{10, 18, 5}` → `At.X == 10`; at `{10, 18, 22}` → `At.Y == 19`; in `image.Rect(0, 3, 80, 24)` at `{10, 18, 1}` → `At.Y == 3`.
  - `TestACardShedsRowsInOrder` (Review Focus 1): rows Heading, Rule, State, Detail, Under, Task, Prompt, Folder, Model, Stats and three Subagents rows, in `image.Rect(0, 0, 80, h)` at Head 0: h 15 keeps all 13; 14 no Subagents; 12 the same 10; 11 no Stats; 10 no Model; 9 no Folder; 8 no Prompt; 7 no Task; 6 no Under; 5 no Detail (Heading, Rule, State); 4 the same three, `At.Y == 0`. `len(Lines)` is the rows kept plus 2.
  - `TestANarrowAreaCutsTheText`: in `image.Rect(0, 0, 30, 24)` a row of 40 `x` → `W == 30`, line `" " + 27 × "x" + "…" + " "`; a heading `Left [{"[cc]"}, {" cc·api-gateway-service-long", Bold}]`, `Right {"·a3f2"}` with a row of 5 cells, in `area80` → line `" [cc] cc·api-gateway-service-long  ·a3f2 "` and at `W` 20 (the area `image.Rect(0, 0, 20, 24)`) → `" [cc] cc·ap…  ·a3f2 "`; in `image.Rect(0, 0, 15, 24)` → `W == 20`, `At.X == 0`.
  - `TestAWideClusterIsNeverSplitByACut` (Review Focus 2): a row `"a" + 25 × "漢"` → `" a" + 20 × "漢" + "…" + " "`; a row of 25 × `"漢"` → `" " + 20 × "漢" + "…" + "  "`; every line's `Cells == W`.
  - `TestFigureAnchorIgnoresTheBreath`: `FigureAnchor(image.Rect(50, 23, 58, 35), layout.Point{X: 54, Y: 24}) == {50, 58, 12}`; `image.Rect(50, 22, 58, 34)` with the same label: `Head == 12`.
  - `TestCardAreaIsTheTextAreaInsideThePicture`: `CardArea(Bounds{W: 65535, H: 65535}, 140, 42) == image.Rect(0, 0, 140, 42)`; `CardArea(Bounds{X: 3, Y: 5, W: 100, H: 60}, 140, 42) == image.Rect(3, 3, 103, 32)`; `CardArea(Bounds{W: 65535, H: 65535}, 55, 23) == image.Rect(0, 0, 55, 23)`.
  - `TestALayerComparesAndClonesItsCard` (span_test.go): layers differing only in a card (nil against set, then one span's ink) are not `Equal`; a `Clone`'s card lines share no memory (changing the clone's `Lines[1][0].Text` leaves the original).
- [ ] **Step 2: Run `go test ./internal/scene/text/`.** Expected: FAIL (undefined: `LayCard`).
- [ ] **Step 3: Implement `cardbox.go` and `Layer.Card`.**
- [ ] **Step 4: Run `go test -race -count=1 ./internal/scene/... ./internal/tui/`.** Expected: PASS.
- [ ] **Step 5: Gate and commit** `feat: the card is laid out beside its figure`.

### Task 5: A hovered or picked agent shows its card

**Files:**
- Modify: `internal/tui/office.go` (`Paint`, `card`), `internal/tui/text.go` (`paintText`, the card writer)
- Test: `internal/tui/card_test.go` (new)

**Interfaces:**
- Consumes: Tasks 3-4's `text.CardRows`, `text.LayCard`, `text.FigureAnchor`, `text.CardArea`, `text.Card`, `Layer.Card`; `Office.lit`, `highlighted`, `scene.Engine.FigureBounds`.
- Produces (package `tui`):
  - `func (o *Office) card(id agent.ID, agents *agent.Scene, drawn *scene.Frame, cols, rows int, now time.Time) *text.Card`: nil when `agents` has no slot for `id` or `drawn` no placement; else `LayCard(CardRows(slot, agents, o.th, now), FigureAnchor(o.e.FigureBounds(p), p.LabelAnchor), CardArea(drawn.Text.Within, min(cols, drawn.Pixels.W()), min(rows, drawn.Pixels.H()/2)), o.th)`.
  - `Paint`: right after `f.Text = o.highlighted(id)`, `f.Text.Card = o.card(id, agents, &drawn, cols, rows, now)`. `o.hit` keeps the engine's text, so `hitTest` never sees the card.
  - `paintText` writes the badges, bubbles, signs, then the card: for each line `i`, at the pixel point `(At.X, (At.Y+i) * layout.CellRows)` with `text.Left` through `textWriter.line`, first `W` spaces on `Bg`, then the line's spans (each span's ink as foreground, `Bold`, on `Bg`). A card is cut as every line is: at `within`, the scene's columns and rows, by whole clusters; a wide cluster it cuts in two gives its cell back (`put`).

- [ ] **Step 1: Write the failing tests** (card_test.go). `paneAt(key, desk)` is `idleAt(key, 0, desk)` with cwd `/home/u/` + key, label `CwdDerived("cc·" + key)`, prompt `"fix the flaky test"`, model `"opus"`, `StateStartedAt = t0 - 4m`; `cardText(c)` its lines' texts; `inCard(c, p)` whether cell `p` lies in the box `[At, At + (W, len(Lines)))`.
  - `TestTheLitAgentHasACard`: `threeAtDesks()` at `testCols × testRows`: nothing lit → `f.Text.Card == nil`; `PickNext` (b) → the card's heading line ends with `text.SuffixOf(idOf("b")).Tail() + " "`; hovering a's `cellOver` → a's suffix; the pointer moved off → b's again; `PickClear` → nil.
  - `TestAHoveredCardAndAPickedOneSitTogether`: b picked → card P; the pointer over b → card H: `P.At == H.At`, equal lines.
  - `TestTheCardSitsBesideItsFigure`: `paneAt("a", 0)`, `paneAt("b", 1)`, a picked: `At.X == FigureBounds(a).Max.X + 1`, `At.Y == a.LabelAnchor.Y / 2`; the box holds no cell of a's figure (either half) and none of a's badge line (`text.LineAt` of its badge).
  - `TestTheCardFollowsAWalker`: the leaving agent of `TestAFigureWalkingOutIsHoveredAndPicked` picked over its frames: each frame's card is at `FigureAnchor` of that frame's placement (`At.X` is `Max.X + 1`, or `At.X + W == Min.X - 1` when flipped), and some two frames differ in `At`.
  - `TestTheCardFollowsTheNewestScene`: b picked; the scene swapped for one whose b has prompt `"ship it"`: the next frame's card has a line `" › ship it"` plus padding.
  - `TestAGoneAgentDropsItsCard`: b picked; b removed from the scene: the next frame's card is nil.
  - `TestTheCardIsTheSameUnderStillAndFull`: the same scene of `paneAt` agents with b picked, painted at `t0` by a `clock.Still` office and a `clock.Full` one: equal cards.
  - `TestAPressUnderTheCardGoesToTheFigure` (Review Focus 3): `paneAt("a", 0)`, `paneAt("b", 1)` with `goer`, a picked: every agent whose `cellOver` lies in the card (premise: b's does; fail otherwise) is gone to by a press there.
  - `TestAPressOnAFigureUnderItsOwnCardGoesToIt` (Review Focus 3): one `paneAt("a", 0)` with a 60-char prompt at `Need()` (55 × 23 cells), picked: the card is 44 wide and holds a's `cellOver` (premise); a press there goes to a.
  - `TestTheCardIsWrittenLastAndFilled` (paintText, `overPicture`): a layer with a badge, a bubble and a sign under a card's box: those cells show the card's text, every cell of the box has background `TooltipBg`, the title's cells are bold.
  - `TestACardIsCutAtThePanesEdges` (Review Focus 1): a 20 × 6 card at `(cols-5, rows-2)` of a 30 × 10 scene: only cells with x < 30 and y < 10 are written; the footer row (y = 10) keeps no `TooltipBg`; the visible part of the box is all `TooltipBg`.
  - `TestNothingUnsafeReachesTheCard` (Review Focus 2): a slot built raw with prompt `"a\x1b[2Jb‮c"`, cwd `"/x/\x07y"`, a target `"go\ttest"`, its card laid out and painted: no written cell holds a rune where `neverShown`.
- [ ] **Step 2: Run `go test ./internal/tui/ -run Card`.** Expected: FAIL (`f.Text.Card` is never set).
- [ ] **Step 3: Implement** `Office.card`, the `Paint` line and the card writer; update `paintText`'s doc for the new order.
- [ ] **Step 4: Run `go test -race -count=1 ./...`.** Expected: PASS, `internal/refimg` included, no change under `internal/refimg/testdata`.
- [ ] **Step 5: Gate and commit** `feat: a hovered or picked agent shows its card`.

### Task 6: README, and the owner's check list

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Update `README.md`.** After the list of keys in the office, one paragraph: pointing at a figure, or picking it with Tab, opens its card beside it: what the agent is doing and on what, the last prompt you gave it, its folder, the model, how long it has been in its state, its context and cost when tuios knows them, and what its subagents are doing. A click still goes to the agent's pane, even under the card.
- [ ] **Step 2: Run the full gate.** Expected: clean.
- [ ] **Step 3: Commit** `docs: the agent card in the README`.
- [ ] **Step 4: Write the owner's check list into the task report** (no file), for the controller to hand on. In a tuios pane with the office open (after `go build -o ~/.local/bin/tuios-agent-floor ./cmd/tuios-agent-floor`, the owner's step):
  1. Point at an agent: a card opens a cell right of the figure (left of it near the right edge), from its head down, the badge left clear. Move off: it closes. Tab to the same agent: the same card in the same place; Esc closes it.
  2. A working Claude Code pane: `● working · Bash` in the tool's color, the command under it, `› ` your last prompt, `▤` the folder's tail, `◷ 4m working · ctx 612k`. With the status line feed installed: `★ opus`, `ctx 612k/1M`, `$1.20`; at 80 percent or more `near` in the warning color.
  3. A pane asking for you: `◐ needs you` and `?` with the reason.
  4. Start subagents: the lead's card lists at most four, running first with their tool; a finished one shows its result for a minute (five when failed); more show `+N more`. Point at a subagent: `↳ under` its lead, `› ` its task, `◷ 2m working · 7 tools`.
  5. A small split pane: the card stays inside the office, drops rows (subagents first) and never covers the footer.
  6. Click a figure the card covers: you land in that agent's pane.
  7. `--motion still` and `p`: the card still opens; under `p` its time holds with the picture.
  8. Say whether the prompt line and the commands on the card are fine on your screen (the design's decisions 1 and 2), and whether the suffix shown on every card bothers you.
