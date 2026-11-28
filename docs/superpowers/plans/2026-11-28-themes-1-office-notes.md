# Themes, stage 1: notes

## Left for later

Findings of final review C (`.superpowers/sdd/2026-11-28-themes-1-office/final-review-c.md`) that the stage-1 fix wave did not take. Each is the reviewer's line.

### Painters

- **M2. A sign that dims must stutter.** `world/parts.go:252` (`StutterFlashesMS`, no `len` tag; the default is 1 to 64). An empty `stutter_flashes_ms` is refused, so a theme cannot keep `neon_dim` and drop the stutter. `room.shortestFlashMS` handles "none", which cannot happen. (World's; read, not run.)
- **M3. `paint.Context.Signals` is never read.** `paint/frame.go:29`, set at `engine.go:253`. Every signal is gated in `figure`, `light` or `room`. The field is dead plumbing, and it invites a second gate in `paint`. Left: tests in `paint` and `engine.go` build it.
- **M4. Small per-frame costs, none measurable.** `paint/background.go:49` `carpetOf` allocates the tone table every frame, and `at` divides by a variable period for every floor pixel. `figure/pose.go:33-39` `in.piece` does a map lookup and a scan of piece names for every placement, every frame. `paint/piece.go` `applianceOverrides` and `paint/figures.go` `propOverrides` build a map a call, as the functions they replace did. Benchmarks: one more allocation a frame, no slowdown.
- **M5. The `Halo` signal and its four values change no pixel of any office frame the reviewer drew.** `paint/frame.go:100` paints the halos before the fixtures, and the desk art covers the patch. The frame net cannot catch a wrong read of `monitor_halo_intensity`, `_w`, `_h` or `_share`; only light's unit tests hold them.
- **M6. Signals depend on each other in ways `world.Signals` does not say.** `Halo` shows nothing without `MonitorGlow`. (`FaceTint` needed it too: fixed, I3.) `IdleDim` off also removes the standby glow of occupied desks and stops a vacant floor's lamps dimming, while `NeonDim` still starves the sign of that same vacant room. With `token_tower` off, only the papers go; the cup stays.
- **M7. No painter consults a part's `Kind`.** All of the painter packages; `Wall.Band` is not read at all. Fine for stage 1 (one kind a part); the same gap as I4, which is not in this wave's painters.
- **M8. Identity is proven on amd64 only.** The goldens, the reference images and the reviewer's probe ran on linux/amd64. The refactor kept the explicit `float32(...)` casts that stop arm64 fusing a multiply-add; nothing ran on arm64.
- **M9. The built-in painters' catalog is closed to a theme.** `paint/piece.go:16` (`painters`). Eleven painters draw pieces by code a catalog entry names; their colours are the variant's and the part's, their shapes are code. This is the design's "built-in computed kind"; the design's as-built section now says so.
- **I1 (Important, not taken by F3).** A seam above 0.5 paints black into the sky, and with 16 sky bands panics: `outside/sky.go:88-91` `band` returns `light.Nearest(...)` unclamped (fix: `min(..., s.n-1)`, or cap `Seam` at 0.5 in world). It is an Important, in `outside`, listed here only because this agent's scope was the minors there; whoever takes it should check the other agents did not.
