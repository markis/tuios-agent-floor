# tuios-agent-floor

An animated pixel office for a [tuios](https://github.com/Gaurav-Gosain/tuios) pane: one figure per agent pane, at a desk, busy or idle.

The office is based on an earlier MIT-licensed office project (see `LICENSE`), without its Claude feed. The `hawkthorne` theme's art, under `assets/themes/hawkthorne/`, is not MIT: it is the fan game's, licensed CC BY-NC 4.0, as its `CREDITS.md` says.

## Usage

`tuios-agent-floor` runs inside a tuios pane. It reads the agents tuios tracks from tuios's socket, `$TUIOS_SOCKET` (else tuios's default place for it), and `$TUIOS_SESSION` names the pane's session. It reads, and only ever moves tuios's focus (switch-session and focus-window and, for another machine, open-host-connection) when you pick a figure, and as a plugin it sets its dock cell (plugin-cell); it never types into a pane. In its state directory only its log and its crash file. As the plugin's pane, it also records that pane in the plugin's state folder while it is open, so that the dock cell can bring it to the front.

    tuios-agent-floor [--theme THEME[/VARIANT]] [--layout NAME] [--motion MODE] [--max-desks N]

- `--theme`: the theme and its colour variant, such as `office/dracula` (default: the config's, else `hawkthorne`, in its first variant, `day`). A variant's name alone, such as `dracula`, is that variant of `office`. See Themes below.
- `--layout`: the office's layout, a built-in one such as `open-floor` or `office` (default: the config's, else the theme's, which for `hawkthorne` is `hawkthorne`). See Layouts below.
- `--motion`: how much moves: `auto`, `full`, `calm` or `still` (default: the config's, else `auto`, which is calm over SSH or in tmux).
- `--max-desks`: the most desks on a floor, at least 1 (default: the config's, else what fits).

An agent walks in from the elevator when it takes a desk (its pane starts, the office opens, or it moves down to a free desk on a lower floor) and walks out to the elevator when its pane closes. Under `--motion still` agents appear at and leave their desks at once and the elevator stays shut.

An idle agent now and then gets up, walks to the coffee counter, the couch, a meeting room, an appliance (printer, vending machine, snack shelf) or just the window, stays a while and walks back. One coming back from the counter carries a coffee, and the cup stays on its desk, steaming for a couple of minutes. Two agents at one spot chat in bubbles over their badges. One away from its desk when its pane starts working or asks for you hurries back. Under `--motion still` nobody leaves their desk.

Switching floors drops a floor's walks; when you look at it again they are worked out afresh by wall time. A floor looked at again, or the pane resized, shows its wanderers back at their desks. An arrival still inside its first 4 seconds walks on from where the clock puts it; a later one is already at its desk, and an exit that was under way starts again from the chair.

The windows look out on a city that stays as it is, under a sky that keeps the hour: the sun and the moon on their arcs, stars at night, dawn and dusk. The clouds are the machine's CPU over the last ten minutes, the oldest at the west end of the windows and the newest at the east: the busier it was, the more and the bigger the clouds, and they drift west as time passes. The sky starts clear when the office opens, and a machine whose CPU can't be read shows no clouds. Under `--motion still` the clouds step once every 15 seconds.

The config file is `$XDG_CONFIG_HOME/tuios-agent-floor/config.toml`, else `~/.config/tuios-agent-floor/config.toml`. Its keys are `theme`, `layout`, `motion` and `max-desks`, and `[[pets]]` stanzas for the pets. A theme, layout or motion it doesn't know, or a `max-desks` of 0, is left at its default, with a warning where the office is run. A value of the wrong type, such as `theme = 3`, makes the file malformed: all its settings go back to their defaults, with a warning.

## Themes

A theme is the whole look of the office: its layout, its room and furniture, how its agents look, which live signals it shows, and its colour variants. Themes are built into the binary, each a directory under `assets/themes/`. There are three:

- `office`: the office as it has always been drawn. Its variants are `normal`, `cyberpunk`, `dracula`, `tokyo-night`, `catppuccin` and `gruvbox`, and `normal` is its first.
- `study-room`: a library's study room around one long wooden table, with a plank floor, a wainscoted wall, arched windows onto a sky with no city (the CPU's clouds cross it), a brass clock. Its variants are `day` and `night`, and `day` is its first. It is built on `office` and takes from it what it doesn't draw anew, and its layout is the built-in `study-room`.
- `hawkthorne`: the fan game Journey to the Center of Hawkthorne's study room with its characters as the agents, Jeff, Britta, Abed and the rest, cut from the game's sprites at half size, twice as tall as the study room's figures. The room's blue diamond wallpaper, grey blinds, purple carpet, clock, tall plant, potted plant and red chairs are the game's; its door follows the owner's reference, and a lounge on the left holds two couches after the game's couch2 around a coffee table, a red chair stands at each end of the table and a supply counter with a globe and paper boxes under the windows, its cork board of flyers on the band above, an old desktop with a stack of red encyclopedias in the north-west corner, a small TV on a cart beside it and an air vent in the floor by the table, after the show's room. The rest of its furniture is the study room's, in the show's light oak and burnt orange, and its light is the study room's. Its variants are `day` and `night`, and `day` is its first. It is built on `study-room`, with the owner's door and a deeper table, and it is made for its own layout, the built-in `hawkthorne`, whose table is deep enough for characters that tall. The art is the game's, licensed CC BY-NC 4.0, and is for non-commercial use only: `assets/themes/hawkthorne/CREDITS.md` credits Project Hawkthorne, links the license and says what was changed. It is the default theme. It needs a pane of at least 64 columns by 40 rows: a smaller one, such as 63x40, 64x39 or 80x24, reads "too small", where `study-room` and `office` still draw.

Choose a theme and a variant with `theme = "office/dracula"` in the config file or `--theme office/dracula` on the command line, or `theme = "study-room"` and `"study-room/night"` for the study room, and `theme = "hawkthorne"` and `"hawkthorne/night"` for the fan game's cast. A theme's name alone, `office`, `study-room` or `hawkthorne`, draws its first variant. A variant's name alone, `theme = "dracula"`, is that variant of `office`, so a config written before there were themes keeps working. A theme or variant the office doesn't have gives a warning in the config file and falls back to `office`; on the command line it is an error that lists every `theme/variant` pair, as `tuios-agent-floor --help` does.

The theme's layout is the default. `layout =` in the config and `--layout` still choose another, and it is checked against the theme's furniture catalog as the office starts: a layout that uses a piece the theme lacks is refused there, with the piece named (see `docs/LAYOUTS.md`). So the layout `hawkthorne`, whose deep table only that theme's pack has, is refused under `office` and `study-room`. The `hawkthorne` theme draws on other layouts, but its characters are then seated at desks spaced for smaller figures, and overlap where the desks are close.

A theme can bring its own characters. The study room has seven, each drawn in every pose, and they are handed out in the order the agents arrive: the first agent to appear is the first character, the second the second, and so on. A character stays the same while its agent runs, and a character freed when its agent leaves goes to the next to arrive. Past the seventh agent the characters come round again in other colours. A subagent wears its parent's character. The office's agents are not characters in this sense: each looks as its outfit seed makes it. The study room's characters and all its art are original. The `hawkthorne` theme's cast is 34: the game's 20 characters, then 14 of them again in a second costume from the show's own episodes, such as the astronaut suits and the paintball gear. Past the 34th agent the cast comes round again from the first, in the same colours.

## Layouts

With no layout chosen the office is the layout `office`: the office the program used to draw by its own code, now drawn as layout files. Each floor takes the file of the variant that office gave it, and `office` is still a name you can choose (`layout = "office"` or `--layout office`). Floor 0 is exact at the three reference panes; the other floors are exact only where each drawing was made. Elsewhere it seats the original's number of desks on nearly every pane up to 320x220 pixels, but it often puts the desks, and the stops agents walk to, in other places, so agents often sit at other desks than before; `docs/office-files-differences.md` measures how often and lists what stays different, and the numbers in this paragraph come from it. On panes larger than 320x220 pixels the files are accepted as they are: there they mostly seat more desks than the original office did, up to 62 more at the largest pane measured (1000x798), and a few fewer on some wide ones (the last table of that document). The original office is not in the program any more. Its code, `layout.Compute`, stays in the source as the yardstick: the tests and the two developer commands (`cmd/layoutgen`, `cmd/layoutdiff`) compare the files against it, and a test checks that the built `tuios-agent-floor` and `snap` programs link none of it. `open-floor` is another built-in layout: a lounge and a pantry on the west, rows of desks that grow with the pane, and a lane along the south. The five files `office` is made of can be chosen too: `office-standard`, `office-senior`, `office-open-plan`, `office-lounge` and `office-dense` each put that one variant on every floor. Choose one by name with `layout = "open-floor"` in the config file or `--layout open-floor` (or `office`) on the command line, and look at it without running the office with `go run ./cmd/snap --layout open-floor out.png`. `open-floor` needs a pane at least 94 columns wide and 35 rows tall; a smaller one reads "too small".

`study-room` is another built-in layout: a library's study room around one long wooden table, its agents seated on both sides of it, with bookcases, a chalkboard and a few fantasy touches in a warm storybook palette of its own sprites. The table grows longer with the pane (8 seats at 100x40 cells, 16 at 168x59, 22 at 226x75), and smaller panes, down to the smallest an office fits, get smaller drawings of the room. The guide's "The `study-room` layout" section describes it.

`hawkthorne` is the `hawkthorne` theme's layout: the study room with a deeper table, for characters twice as tall (4 seats at 100x40 cells, 12 at 168x59, 18 at 226x75). Its table's pieces are that theme's own, so it lays out under that theme only. It needs a pane at least 64 columns wide and 40 rows tall; a smaller one reads "too small". The guide's "The `hawkthorne` layout" section describes it.

A layout is a text file you draw as a grid of characters. `docs/LAYOUTS.md` is the guide to writing one.

`go run ./cmd/layoutgen` writes today's office at one pane size as a layout file to start from; the guide's "Starting from today's office" section says how. The file is exact at that pane and only grows beyond it; `office` is the one that follows the pane's size the way the original did, as a chain of such files.

## In tuios

Each tagged release carries archives for Linux and macOS, on amd64 and arm64: <https://github.com/markis/tuios-agent-floor/releases>. Each holds the binary, this README, `LICENSE` and the hawkthorne art's credits, with a `SHA256SUMS` file beside the archives. Unpack it and put `tuios-agent-floor` on your `PATH`. Homebrew users can install it from the tap:

    brew tap markis/tap
    brew trust markis/tap
    brew install tuios-agent-floor

Or build the binary where your `PATH` finds it:

    go build -o ~/.local/bin/tuios-agent-floor ./cmd/tuios-agent-floor

Then add one entry to `~/.config/tuios/config.toml`:

```toml
[[keybindings.command]]
key = "prefix+alt+o"
type = "pane"
command = "tuios-agent-floor"
description = "Office"
```

`type = "pane"` opens a new pane next to the focused one and closes it when the office exits; `description` is its name in the command palette. Check that the key is free with `tuios keybinds doctor`. Running `tuios-agent-floor` by hand in any tuios pane works the same.

Keys in the office:

- Tab and Shift+Tab: pick the next or previous agent.
- Enter: go to the picked agent's pane.
- Esc: drop the pick.
- A click on a figure: go to that agent's pane (one walking out has none left).
- `j` / `k`: move between floors.
- `p`: pause.
- `q`: quit.

Pointing at a figure, or picking it with Tab or by a click, opens its card beside the figure. The card shows what the agent is doing and on what, the last prompt you gave it, its folder, its model when tuios gives it, how long it has been in its state, its context and cost when tuios knows them, and what its subagents are doing. A lead's card lists up to four subagents; a subagent's card shows its task in place of a prompt. The card follows the pointer while it is over a figure. A figure you picked, with Tab or by clicking, keeps its card when the pointer is elsewhere, until Esc, until you switch floors, or until it leaves the office. Pointing at another figure shows that figure's card meanwhile. A click still goes to the agent's pane, even when the card covers the figure.

Agents on machines you linked with `tuios hosts` work in the same office and take desks like anyone. Their card names the machine (`⌂ name`) but shows no prompt, model, cost, context or subagents, which tuios does not send across a link. A click goes to the agent's pane on that machine: tuios moves your client to that machine's session, and go-to brings you back to the office. When a link drops, that machine's agents stay at their desks while tuios redials it. Once tuios gives up redialing and the machine is unreachable, they walk out, and they walk back in when it returns. A window of yours whose process runs on another machine (`tuios new-window NAME --host HOST`) names the machine too, and stays through a reconnect as tuios keeps it.

The office needs the pane's `admin` grant to list every session and to move tuios's focus. A pane you open from a key binding holds `admin` under tuios's open default, so nothing needs approving.

The config lives at `~/.config/tuios-agent-floor/config.toml`. A `config.toml` from the earlier office can be copied there, since the keys are the same.

The furniture is described in `assets/themes/office/pack.toml`, one `[furniture.NAME]` table per piece. A table's numbers set the piece's size, the ground it blocks, where agents stand and sit at it and how long they stay; change one and the office follows. Its art comes from its sprite, or from its built-in painter.

### Colours over SSH

If the office shows your tuios theme's colours (one-dark, say) instead of its own, tuios is sending 256 colours to your terminal. The office draws in 24-bit colour, but tuios steps every colour down to its palette when the client it attaches from has `TERM=xterm-256color` and no `COLORTERM` (tuios's `docs/THEMES.md`). That is what happens over SSH: `ssh` passes `TERM` through but not `COLORTERM`.

Set it on the machine you attach on, in your zsh environment file (for example `~/.config/zsh/zshenv`):

```zsh
export COLORTERM="${COLORTERM:-truecolor}"
```

The `${COLORTERM:-…}` form keeps a value your terminal sets itself. Instead, `SendEnv COLORTERM` in your SSH client config with `AcceptEnv COLORTERM` in the server's `sshd_config` does the same, and `COLORTERM=truecolor tuios attach` fixes one session.

tuios reads the terminal's colour support when the client starts, so detach, open a fresh shell (a new SSH login, or `exec zsh -l`), and run `tuios attach` again.

### As a plugin

`tuios-plugin.toml` at the root of this repo makes it a tuios plugin. From a terminal outside tuios:

    tuios plugins install --grant admin /home/markis/src/tuios-agent-floor

and type `admin` to approve. A pane a plugin opens holds no more than the plugin, so it asks for `admin`: listing every session and moving the focus both need it. The approval covers the hash of `bin/tuios-agent-floor`, so each rebuild drops `admin` at the plugin's next start until you run this again:

    tuios plugins approve --grant admin local.tuios-agent-floor

Until then the plugin cannot list sessions or set its cell. That is why the key binding is the way to run it while you change the code. The two can coexist.

The plugin also adds a dock cell on the right, `office ●N ◐M`, which says how many agents work and how many need you. Clicking it brings the office's pane to the front, or opens one when none is open. A startup process (`tuios-agent-floor --dock`) keeps the cell current, and it always runs, whether or not the office is open.

tuios runs that process when the daemon starts, when you enable the plugin, and when an install restarts the plugin. An install made before the plugin had a dock cell needs the install command above again, or a daemon restart, to start the dock: `approve` does not run the startup process of a plugin that has already started. After a rebuild, the dock that runs keeps the old binary until the plugin restarts. tuios 0.13.3 has no `tuios plugins restart`, so run the install command again, or `tuios plugins disable local.tuios-agent-floor` and then `tuios plugins enable local.tuios-agent-floor`.

The dock writes its warnings to the office's log, `$XDG_STATE_HOME/tuios-agent-floor/tuios-agent-floor.log` (else `~/.local/state/tuios-agent-floor/tuios-agent-floor.log`), as they happen, and to its stderr. `tuios plugins log local.tuios-agent-floor` shows that stderr only once the dock has ended: tuios keeps a process's output when it ends, and the dock runs until it fails, or until disabling or restarting the plugin kills it. A daemon that stops takes that log with it. The plugin runs on Linux and macOS.

### Tests against a real tuios

`go test ./internal/tuios/` includes `TestTheSourceAgainstAScratchTuios`. It starts its own `tuios daemon` with every XDG directory under a temporary folder and no `TUIOS_*` variable, so it never reaches your daemon. It is skipped with `-short` or when `tuios` isn't on `PATH`.
