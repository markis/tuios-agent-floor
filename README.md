# tuios-office

An animated pixel office for a [tuios](https://github.com/Gaurav-Gosain/tuios) pane: one figure per agent session, at a desk, busy or idle.

The office is copied from pixoffice at commit fb7c9f5, itself a Go port of pixtuoid (MIT, see `LICENSE`), without pixoffice's Claude feed.

## Usage

`tuios-office` runs inside a tuios pane. It reads the agents tuios tracks from tuios's socket, `$TUIOS_SOCKET` (else tuios's default place for it), and `$TUIOS_SESSION` names the pane's session. It writes nothing to tuios, and in its state directory only its log and its crash file.

    tuios-office [--theme NAME] [--motion MODE] [--weather NAME] [--max-desks N]

- `--theme`: the color theme (default: the config's, else `normal`).
- `--motion`: how much moves: `auto`, `full`, `calm` or `still` (default: the config's, else `auto`, which is calm over SSH or in tmux).
- `--weather`: `clear`, `rain`, `storm`, `snow`, `fog`, `overcast`, `windy` or `smog` (default: by the clock).
- `--max-desks`: the most desks on a floor, at least 1 (default: the config's, else what fits).

The config file is `$XDG_CONFIG_HOME/tuios-office/config.toml`, else `~/.config/tuios-office/config.toml`.
