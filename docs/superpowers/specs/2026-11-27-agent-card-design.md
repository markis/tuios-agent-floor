# Agent card

Status: draft for the owner's review, 2026-11-27.
Branch: `card`, from `main` at 297735c.

## Intent

The owner first wanted to "zoom/click into agents" and see "a highlevel view of
the agent" before going to its terminal. tuios-agent-floor already goes to the
agent's pane on a click or Enter. What it lacks is the high-level view: today a
hovered or picked agent only gets its name badge inverted.

This slice adds that view as a card. When the pointer is over an agent, or Tab
has picked one, a small card opens beside the figure. It says who the agent is,
what it is doing and on what, what you last asked it, where it works, how long
it has been in its state, how full its context is, and what its subagents are
doing. You read the card and then decide whether to go to the agent's pane.

## Goals

- A card for the agent the badge highlight already follows: the hovered one,
  else the picked one (`Office.lit`). No new keys.
- The reference card, ported: a filled box in the theme's tooltip colors
  (`TooltipBg`, `TooltipTitle`, `TooltipText`, `TooltipDim`, already in
  `internal/scene/theme`). It has a heading, a rule, then rows, opens below its
  anchor and flips above when there is no room. Reference: its scene
  `tooltip.rs` (`agent`, `Tooltip::card`, `place`) and its panel `tooltip.rs`
  (`paint_tooltip`). Read the Rust only; never build or run it.
- The card shows what tuios already knows and the office currently drops: the
  tool's target, the last prompt, context use, and the model and cost when a
  feed gives them. It also shows each subagent's task.

## Non-goals

- A dashboard of every agent. Owner, 2026-11-27: skip it, because tuios's
  agents view (`ctrl+b i`) already lists every agent.
- Answering an agent's prompt or typing into it from the card. That is the
  agent's pane, one click or Enter away.
- Fields tuios does not send: tokens used per session and tool-call counts
  (the reference shows both), and how long the agent has existed. `CreatedAt` is when
  the office first saw the slot, so it would reset every time the office
  starts.
- Any change to tuios, to the scene picture (pixels), or to `cmd/snap`.
- Mouse actions on the card itself: clicking it, scrolling it, links in it.

## Anti-goals

- The card must never block going to an agent. A click on a figure still goes
  to it, even when the card covers the figure or part of another one.
- Text from an agent must never reach the terminal raw. Prompts, tool targets,
  subagent descriptions and reasons can hold escape sequences, tabs, newlines
  and wide characters. Pass them through `agent.DisplaySafe` and cut them by
  cells, not by runes.
- The card must never cover the footer row, and never draw outside the office
  pane.

## Constraints

- Target the installed tuios 0.13.3 (commit 135eb82). Take wire fields from its
  docs (`git -C ~/src/tuios show 135eb82:docs/AGENT_STATE.md`, `…:docs/protocol.md`),
  not the newer checkout.
- `.golangci.yml` is the owner's. Never edit it, and all code passes it with 0
  issues.
- Tests never touch the owner's live tuios daemon, socket, Claude files or tmux.
  The existing scratch-daemon e2e test is the only thing that runs tuios.
- The earlier office and the reference are read-only. No Rust is built or run.

## What tuios sends (checked)

On 2026-11-27 the owner's live daemon answered `list-agents --json` for two
Claude Code panes. Only the keys were read, not the values. Each pane had `meta`
keys `now` (working only), `prompt` and `context_tokens`, and a `context` object.
Neither had `model` or `cost`, which come only from the opt-in status line feed
(`tuios integration install claude-code --statusline`) or protocol panes.

From the 0.13.3 docs:

- `meta.now` is the tool and its target, such as `Bash: go test ./...`, while
  working.
- `meta.prompt` is the first line of the last prompt you gave the agent.
- `meta.model` and `meta.cost` are optional strings, such as `opus` or `$1.20`.
  Meta values are cut to 80 characters with control characters removed.
- `context` is per row, `null` when no source said anything. Its fields are
  `tokens`, `window` (only when known), `percent` and `near` (true at 80
  percent or more).
- The activity stream's `tool` entry carries `tool` and `target` separately.
  The office already decodes `Entry.Target` but drops it.
- `subagent_list` rows hold `id`, `type`, `description` (what it was asked),
  `state` (`running`, `done`, `failed`, `stopped`), `started_at`, `ended_at`,
  `now`, `last`, `tools` (a count) and `result` (the first line it ended with,
  or the error). The strings are cut to 80 bytes with likely secrets masked. A
  finished subagent stays on the list for one minute (`done`, `stopped`) or
  five (`failed`). The list holds at most 16.

## Approaches

The owner picked one of three, on 2026-11-27:

- **A. A card over the office beside the agent (picked).** This is the reference's
  card. You keep looking at the figure while you read, and it fits subagents.
  It covers part of the office, which matters most in a small split pane, so
  the card sheds rows when it doesn't fit (see Placing the card).
- B. The status line at the bottom shows the agent. It never covers the office,
  but it fits a line or two, has no room for subagents, and your eye has to
  leave the figure.
- C. A column beside the office. There's room for everything, but it takes
  width from an office that already lives in a pane.

## Design

### What the card says

From top to bottom, a row appearing only when it has something to say:

1. **Heading.** The harness tag (`[cc]`, as the footer and the reference show it) and
   the agent's nameplate in bold title ink, with the nameplate's suffix flush
   right in dim ink. This is the reference's heading, with tuios-agent-floor's own
   `text.Nameplate` and `text.SuffixOf`.
2. A rule across the card.
3. **State.** The state's glyph and word in its footer rung color: working,
   needs you, idle or leaving. A working agent's tool name follows in its
   tool-glow color, as in the reference (`· Bash`).
4. **Detail.** For a working agent, the tool's target (`go test ./...`). For an
   agent that needs you, the reason, led by `?` as in the reference. A leaving agent
   shows neither, as in the reference.
5. **Under.** For a subagent, `↳ under <lead's nameplate>`.
6. **Task.** For a subagent, its `description` (what it was asked).
7. **Prompt.** For a pane, `› ` and the first line of the last prompt.
8. **Folder.** `▤` and a short form of the folder, its tail kept, as the reference's
   `short_cwd`.
9. **Model.** `★` and the model, when tuios has one.
10. **Stats.** `◷` and the time in the current state, such as `4m working`. For a
    pane this comes from tuios's `agent_state_at`, which is already
    `StateStartedAt`; for a subagent it's its run time from `started_at`. Then,
    when tuios has them: context as tuios's agents view writes it (`ctx 612k`,
    `ctx 612k/1M`, or `ctx 42%` from a status line that gave only the percent,
    with `near` in the warning ink at 80 percent or more), the cost (`$1.20`),
    and a subagent's tool count (`7 tools`).
11. **Subagents.** For a pane with subagents on tuios's list, at most four rows,
    running ones first, then the most recently ended. Each has a state glyph
    (running, done, failed, stopped), the type, and what it is on: the `now`
    tool and target while running, else the `result`. A final dim row says
    `+N more` when there are more.

Every agent string goes through `agent.DisplaySafe` and is cut to a cell budget
with an ellipsis. The reference cuts a detail at 34 characters. The builder picks
budgets that keep the card under about 44 cells wide.

### Getting the facts into the office

- **Wire.** `AgentRow` gains `Context` (an optional object: tokens, window,
  percent, near). `SubagentRow` gains `Description`, `Last`, `Tools` and
  `Result`. Check the JSON types against the 0.13.3 docs.
- **Tool target.** The target travels beside the tool. `agent.ToolUse.Detail`
  stays the tool's name, so the footer's tool tally, the tool glow and the
  figures don't change. The target comes from the activity entry's `Target`, or
  from the text after the first `:` in `meta.now` (for a pane) or in a
  subagent's `now`. The builder chooses where the target lives (for example a
  `Target *string` on `ToolUse`) and keeps `Clone` and `Equal` covering it.
- **Pane facts.** Prompt, model, cost and context land on the pane's slot.
  `Slot.Model` already exists. The rest are new optional fields, or one
  optional struct, with `Clone` and `Equal` updated, so a changed prompt
  republishes the scene as any other change does.
- **Subagents.** The lead's slot carries its `subagent_list` as tuios gave it
  (strings made safe). Finished subagents walk out of the office at once, so
  the lead's card can only show their `result` from the lead's own copy. A
  subagent's own slot carries its description and tool count.
- **Folded-in fixes** from the deferred list, since the card shows these
  fields:
  - the folder is refreshed on every merge, where today it is set only when a
    slot is made;
  - a whitespace-only reason counts as none;
  - a subagent's label is refreshed when its type arrives late.

### Placing the card

- **Anchor.** The card anchors to the figure, not to the pointer, so a hovered
  card and a Tab-picked card sit in the same place and follow a walking agent.
  This differs from the reference, which opens at the pointer because it has no
  keyboard pick. The anchor is the figure's right edge at its head row: the
  card opens a gap to the right of the figure and flips to its left when it
  would cross the right edge. It starts at the head's row and goes down,
  shifting up as far as needed to stay inside, so it covers neither the
  figure nor its badge when the pane has room.
- **Inside.** The card stays inside the office's text area (`text.Layer.Within`)
  and never covers the footer row.
- **Shedding rows.** When the card is taller than the area, it sheds whole
  rows in this order:
  1. subagents
  2. stats
  3. model
  4. folder
  5. prompt
  6. task

  It always keeps the heading, the rule and the state. When it is wider than
  the area, its text is cut to the area. In a pane narrower than the card's
  narrowest (the reference's 20 cells), it is clipped at the edge.

### Drawing it

- **Model.** The card is built and placed in pure code: `internal/scene/text`
  or a new small package beside it, given the slot, the scene, the theme, the
  time and the anchor. Inks are resolved there, as a `text.Run`'s are, so the
  painter reads no theme.
- **Frame.** `Office.Paint` builds the card for `lit()`'s agent after
  `highlighted` and hands it to the frame, for example as a new field on
  `tui.Frame`.
- **Painting.** `tui` paints the card last, after the badges, bubbles and
  signs, filling every cell of the box with `TooltipBg`. Text cells are
  written as `paintText` writes them. A pixel frame under a card cell is not
  drawn there.
- **Updates.** The card is rebuilt every frame from the newest scene, so it
  changes as the agent works. It disappears when the hover and the pick are
  both gone, which includes the agent leaving the floor and Esc.
- **Still motion and pause.** `--motion still` and `p` change nothing about the
  card.

## Left to the builder

- Package and type names, field names and where the target lives.
- Cell budgets for each row, and the gap between figure and card, within the
  limits above.
- Whether the card is part of `text.Layer` or a separate frame field.
- How the card's tests pin content. A text dump of the card's cells, like
  the reference's tests, is the suggestion.
- README: a sentence under the office's keys about the card.

## Decisions I made for the owner to check

- **The prompt line is shown.** It is the best one-line summary of what the
  agent is on. It is on screen only while you point at or pick the agent.
- **Tool targets are shown.** Commands and file paths are what tuios's agents
  view shows too. tuios masks likely secrets only in subagent strings, so a
  pane's command can show a token you typed. A card shows only on hover or
  pick.
- **No session length.** The card shows time in state instead, since the
  office does not know when an agent started.
- **Anchored to the figure, not the pointer** (see Placing the card).
