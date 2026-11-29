# Atmosphere: notes from the references

What the reference's city, sky bodies and clouds do, what the pack holds, what
gopsutil gives, and the Go names the plan's tasks build on, with file and line
for each. Implementers take values from here and never re-derive them.

Revisions: the original source at d2b74bb1, paths relative to its scene crate
unless named (read only; never build or run it).
gopsutil v4.26.10 (module cache, `go doc`). tuios-agent-floor at 7a564a2 (branch
`atmosphere`).

The reference draws on a grid of `d` cells to the layout unit; tuios-agent-floor's
painter is its classic one, `d = 1`. At `d = 1`: `layout_point(c) = c` (a cell's
point is its own coordinate, display/pen.rs:22), `Density::ONE` has no building
variant, and every `* d`, `/ d` drops out. Rust `f32` is Go `float32`, `u32`
arithmetic is `uint32` with wrap-around, `x as u16` of a float truncates.

## 1. Slices and the axis (from the design)

| Name | Value |
|---|---|
| sample interval | 1 s (`cpu.Every`) |
| `busy.SliceSpan` | 15 s; a slice starts at `at.Truncate(15 s)` |
| `busy.Kept` | 40 closed slices; `busy.Window` = 10 min |
| a slice's moment | `Start + 7.5 s` |
| x of a moment | `axis.Start + axis.Len() * (1 - age / 10 min)` |
| no cloud below | busy 0.03 |

## 2. outside.rs: what a window shows

- `Wall::glass` (252-258): the clouds' run is `window_run(span)` and the glass
  `glass_rows(rows.end - rows.start)`. The plan keeps `window_run` for the city
  (`Wall.Run`) and puts the clouds on the glass span (`Wall.Axis`, decision 3).
- `Wall::bays_span` (262-267): first bay's `x` to last bay's span end.
- `Outside::of` (388-434) draws the city across `run_x0..` with `run.end - run.start`
  columns and `glass_h` rows; `through` (446-452), back to front:
  ```rust
  let front = self.city.front(self.run_x0, self.d);
  let mut view = self.sky.window(bay, self.rows.clone(), self.d, &front);
  self.clouds.paint(&mut view, self.run_x0, &front);
  self.weather.paint(&mut view);   // glass weather: not ported
  ```
- `CityStrip::front` (573-576): a cell shows the strip at
  `(cell.at.0 - run_x0, cell.glass_offset.1)`; the sky window fills a cell with
  `front(cell)` where it is `Some`, else the sky (celestial.rs:355-360), so the city
  is never under the sky, and clouds skip every cell `front` fills.
- `WindowView::new` (47-80): a cell of the bay's box is glass unless
  `window_frame(ux, uy, size)`; its `glass_offset` is its offset from
  `bay.glass_box(rows)`'s top-left (`dy - 1` in rows at 1x).
- `a_window_shows_the_city_strip_from_its_own_column` (904-953) and
  skyline.rs:626 `a_window_shows_the_strip_from_the_runs_west_end`: Task 3's
  `TestBothPanesOfAWindowShowOneStrip`.

## 3. skyline.rs: the city

### 3.1 Planes and depths (27-123)

```rust
fn band(self, glass_h: u16, altitude: f32) -> u16 {           // :68
    let depth = self.depth();
    let kept = 1.0 - altitude.clamp(0.0, 1.0) * f32::from(depth.altitude_pct) / 100.0;
    (f32::from(pct(glass_h, depth.band_pct)) * kept) as u16
}
pub(crate) fn clear_sky_rows(glass_h: u16) -> u16 {           // :217
    glass_h - Plane::ALL.into_iter().map(|p| p.band(glass_h, 0.0)).fold(0, u16::max)
}
```

| Depth | salt | lift | haze | lit_night_pct | band_pct | altitude_pct | gap |
|---|---|---|---|---|---|---|---|
| FAR (:97) | 3 | 2 | 0.5 | 40 | 30 | 0 | 0..=1 |
| MID (:106) | 41 | 1 | 0.25 | 50 | 50 | 20 | 0..=2 |
| NEAR (:115) | 97 | 0 | 0.0 | 55 | 65 | 45 | 2..=7 |

`pct(v, n) = v * n / 100` (layout/mod.rs:421) is Go's `layout.Pct`. The far
plane is the painter's plain blocks; Mid and Near are the pack's planes.

### 3.2 Constants (126-165)

| Name | Value | Line |
|---|---|---|
| `BLOCK_W` | 2..=5 units | 126 |
| `BLOCK_H_PCT` | 40..=100 percent of the band | 128 |
| `WEST_JITTER` | 4 | 132 |
| `LIT_DAY_PCT` | 4 | 135 |
| `LIT_DAY_GLOW` | 0.25 | 137 |
| `DARK_GLASS_TONE` | 0.5 | 140 |
| `PER_MILLE` | 1000 | 142 |
| `BLINK_CYCLE_MS`, `BLINK_OFF_IN` | 6000..=14000, 12 (at the rest beat only `BLINK_OFF_IN` acts) | 145-147 |
| `BEACON` | `{255, 36, 28}` | 150 |
| `BEACON_IN` | 2 | 156 |
| `BEACON_SALT`, `BEACON_PHASE_SALT` | `0xB1EC`, `0x9A5E` | 162-165 |

### 3.3 Where each building stands: `Skyline::of` (265-329), verbatim

```rust
let kits = Plane::ALL.map(|plane| -> Vec<&'p Building> {
    plane.pack_plane().map_or_else(Vec::new, |p| {
        pack.inner().buildings().filter(|b| b.stands_in(p)).collect()   // name order
    })
});
let mut bands = [0; Plane::ALL.len()];
let mut in_front = u16::MAX;
for plane in Plane::ALL.into_iter().rev() {
    let band = plane.band(glass_h, altitude).min(in_front);
    bands[plane.index()] = band;
    in_front = kits[plane.index()].iter().map(|b| b.size().1).max()
        .map_or(band, |tallest| tallest.min(band));
}
let mut stands = Vec::new();
for plane in Plane::ALL {
    let band = bands[plane.index()];
    if band == 0 { continue; }
    let depth = plane.depth();
    let kit = &kits[plane.index()];
    let mut x = -((hash(depth.salt) % WEST_JITTER) as i32);
    let (mut slot, mut last) = (0u32, None);
    while x < i32::from(run_w) {
        let n = hash(depth.salt.wrapping_add(slot.wrapping_mul(131)));
        let (stand, w) = if kit.is_empty() {
            let w = pick_in(&BLOCK_W, n);
            let h = pct(band, pick_in(&BLOCK_H_PCT, n ^ 0x5A5A)).max(1);
            let top = i32::from(glass_h) - i32::from(h);
            (Stand::Block { x, w, top, hash: n }, w)
        } else {
            let mut pick = n as usize % kit.len();
            if kit.len() > 1 && last == Some(pick) { pick = (pick + 1) % kit.len(); }
            last = Some(pick);
            let building = kit[pick];
            let (w, h) = building.size();
            let top = i32::from(glass_h) - i32::from(h.min(band));
            (Stand::Kit { building, x, top, hash: n }, w)
        };
        stands.push((plane, stand));
        x += i32::from(w) + i32::from(pick_in(&depth.gap, n ^ 0x7777));
        slot += 1;
    }
}
```

`top` is where the art's row 0 sits: a tower taller than its band has its feet
below the sill. A block's windows: `block_window(x, y) = x % 2 == 1 && y % 2 == 1`
(:252), cells counted from the block's top-left.

### 3.4 Which windows burn: `lit` (342-362)

```rust
let depth = plane.depth();
let r = self::hash(hash ^ depth.salt ^ (index as u32).wrapping_mul(0x2545_F491));
let night = depth.lit_night_pct.saturating_sub(LIT_DAY_PCT) as f32;
let share_pct = LIT_DAY_PCT as f32 + night * darkness.clamp(0.0, 1.0);
if (r % PER_MILLE) as f32 >= share_pct * (PER_MILLE / 100) as f32 { return None; }
let span = BLINK_CYCLE_MS.end() - BLINK_CYCLE_MS.start() + 1;
let turn = beat.ms() / (BLINK_CYCLE_MS.start() + u64::from(r) % span);
if self::hash(r ^ turn as u32).is_multiple_of(BLINK_OFF_IN) { return None; }
Some(r / PER_MILLE)
```

At the rest beat `beat.ms()` is 0, so `turn` is 0 and the blink line is
`hash(r) % 12 == 0 -> None`: a fixed set of windows stays dark. `index` is the
window's place: a kit's `art.windows()` index, a block's `ay * aw + ax`. Since
`r % 1000` is a whole number, the lit set of a plane is fixed by
`ceil(share_pct * 10)` (float32), the strip cache's lit threshold.

### 3.5 A plane's colors: `PlaneColours::of` (383-404), verbatim

```rust
let depth = plane.depth();
let o = &theme.office;
let haze = |c: Rgb| c.mix(look.glass_horizon, depth.haze);
let tone = o.building_light.mix(o.building_dark, look.darkness).ramp(depth.lift);
let glass = o.city_dark_window.mix(tone, DARK_GLASS_TONE);
let glow = look.darkness.max(LIT_DAY_GLOW);
PlaneColours {
    facade: haze(tone),
    shade: haze(tone.ramp(-1)),
    roof: haze(tone.ramp(1)),
    glass: haze(glass),
    mullion: haze(tone.ramp(-2)),
    detail: haze(tone.ramp(-1)),
    sign: haze(tone.mix(theme.lighting.twilight_a, look.darkness)),
    lit: o.city_lit_windows.map(|c| haze(glass.mix(c, glow))),
    beacon: haze(glass.mix(BEACON, glow)),
}
```

A lit window's hue is `lit[seed % 3]`; a dark one is `glass`. Go: `Tones.Darkness`,
`Tones.GlassHorizon`, `Office.BuildingLight/BuildingDark/CityDarkWindow/CityLitWindows`,
`Lighting.TwilightA`, `pix.RGB.Mix`, `pix.RGB.Ramp(int)`.

### 3.6 The strip at 1x: `CityStrip::draw` (452-551)

A `run_w × glass_h` grid of optional colors, all empty. The plane colors once.
For each stand, far to near:
- Block: every cell from `(x, top)` to `(x + w, glass_h)`: `window(ay*w + ax)` where
  `block_window(ax, ay)`, else the plane's facade.
- Kit: its sprite's frame 0 recolored with `{key(m): material(m)}` for the seven
  materials (one recolor per building and plane per draw); each opaque pixel put at
  `(x + fx, top + fy)`; then for each window `i` of `art.windows()`, its cells in
  `window(i)`'s color. A carrier collects its light cell (3.7).
- `put` drops a cell off the grid (negative x included).
Then every light cell in the near plane's `beacon` color, over whatever is there.
`window(i) = lit(plane, stand.hash, i, darkness).map_or(glass, |s| lit[s % 3])`.

### 3.7 The tower light (167-213)

```rust
fn carries_beacon(plane: Plane, stand: &Stand<'_>, tallest: u16) -> bool {
    plane == Plane::Near
        && matches!(stand, Stand::Kit { building, .. } if building.size().1 >= tallest)
        && hash(stand.hash() ^ BEACON_SALT).is_multiple_of(BEACON_IN)
}
fn tallest_near(pack) -> u16 { /* max height of the near buildings, else u16::MAX */ }
fn beacon_on(hash: u32, beat: Beat) -> bool {
    (beat.ms() / BEACON_HALF_MS + u64::from(self::hash(hash ^ BEACON_PHASE_SALT))).is_multiple_of(2)
}
```

At the rest beat: on when `hash(stand.hash ^ 0x9A5E) % 2 == 0`, steady. At 1x
`beacon_cells` (197-213) is one cell: the first art row holding a drawn pixel,
and in it the drawn column nearest `width / 2` (the first such on a tie, as
`min_by_key`), at `(x + fx, top + fy)`. The bundled tallest near building is
spire, 18 rows; its tip is column 2 of row 0.

### 3.8 Hashes (587-600; lib.rs:122-124)

```rust
fn pick_in(range: &RangeInclusive<u16>, n: u32) -> u16 {
    let span = u32::from(range.end() - range.start()) + 1;
    range.start() + (hash(n) % span) as u16
}
fn hash(n: u32) -> u32 {
    let mut v = n.wrapping_mul(GOLDEN_GAMMA_32);   // (0x9e37_79b9_7f4a_7c15 >> 32) = 0x9e37_79b9
    v ^= v >> 15;
    v = v.wrapping_mul(MURMUR3_FMIX32_M1);          // 0x85eb_ca6b
    v ^ (v >> 13)
}
```

### 3.9 Tests to port (skyline.rs)

| Reference | Line | Go test (Task 3) |
|---|---|---|
| `all_lists_every_plane_at_its_index` | 613 | `TestThePlanesAreFarToNear` |
| `a_window_shows_the_strip_from_the_runs_west_end` | 626 | `TestBothPanesOfAWindowShowOneStrip` |
| `the_city_is_drawn_far_to_near_across_the_whole_run` | 677 | same name, Go case |
| `a_wider_run_shows_more_of_the_same_city` | 701 | same |
| `a_building_stands_only_in_the_planes_it_names` | 711 | same |
| `every_window_keeps_its_sky_and_shows_every_plane` | 734 | same |
| `from_the_ground_floor_the_nearer_planes_stand_taller` | 766 | same |
| `a_higher_office_sees_the_near_city_lower_and_the_horizon_hold` | 786 | same |
| `aviation_lights_sit_only_on_rooftops_and_blink` | 870 | `TestALightSitsOnATallestNearTowersTip` (no blink) |
| `more_windows_burn_as_it_darkens` | 1038 | same (no beat argument) |

Not ported: the density tests (:805), `a_light_leaves_a_neighbours_pixels_alone`
(:955, finer art only), `aviation_lights_blink_out_of_step` (:1019, no blink).

## 4. The pack's city

`assets/pack.toml:61-67` (palette) and `:812-874` (tables), verbatim:

```toml
"+" = "#2a2e3c"   # a building's facade
"-" = "#1e212c"   # a facade turned from the light
"~" = "#3a3f50"   # a roof line or cornice
"0" = "#3c4152"   # a building's window glass
"|" = "#16181f"   # a mullion between panes
"*" = "#242733"   # rooftop plant: a tank, a mast, a unit
"=" = "#dc8250"   # a rooftop sign's panel

[city]
facade = "+"
shade = "-"
roof = "~"
glass = "0"
mullion = "|"
detail = "*"
sign = "="
```

| Building | Size (w×h) | planes |
|---|---|---|
| curtain | 6×15 | mid, near |
| dome | 7×11 | mid |
| low | 6×6 | mid |
| setback | 6×16 | mid, near |
| sign | 7×9 | mid |
| slab | 8×15 | mid, near |
| spire | 4×18 | near |
| twin | 6×17 | near |
| walkup | 5×10 | mid |

Each `[buildings.<name>]` is `sprite = "building_<name>.sprite"` and `planes`;
each also has a `[buildings."<name>@4x"]` with a sprite that is not embedded
(skip it, as `parseKey` skips `@Nx` animations). In name order the mid kit is
curtain, dome, low, setback, sign, slab, walkup; the near kit curtain, setback,
slab, spire, twin. `0` shares its color with `б` (the water cooler), which is
why windows are found by palette index, never by color.

Rules, the reference's pack/load.rs:107-185 and 352-438: every `[city]` key names a
material (`facade shade roof glass mullion detail sign`); each material is there;
each value one character, opaque in `[palette]`; no two materials share a key;
a base building has a non-empty `planes`, each `mid` or `near`; its sprite is
exactly one frame; every opaque pixel is drawn in a material key (the error names
the file and the pixel's x, y). Windows (`runs_of`, :398-438): scan rows top
down, columns west to east; an unseen glass cell starts a run grown 4-connected
by a stack; each run's cells sorted (`(x, y)` lexicographic); runs in the order
they were started.

Go: `manifest` (internal/scene/art/pack.go:46-50) ignores `city` and
`buildings` today; `readFrames`, `ParseSprite`, `isDensity` and `parseKey`
(piece.go:188-215) are the loader's tools; `Sprite.Recolored(i, over)`
(frame.go:115) recolors by key, so every pixel drawn with a key takes its color;
`indexedFrame.idx` holds palette indices; `Palette.IndexOf`, `Get`
(palette.go:75-96). `TestBundledPackLoadsNoDensityVariant` (pack_test.go:27)
checks `pack.loaded` for `@`.

## 5. celestial.rs: the sky, the sun, the moon, the stars

Constants:

| Name | Value | Line |
|---|---|---|
| `DISC_RADIUS_PX` | 5.0 | 46 |
| `GLOW_PX` | 3.0 | 47 |
| `GLOW_ALPHA` | 0.55 | 48 |
| `MOON_SHADOW` | `{30, 34, 52}` | 52 |
| `HORIZON_FRAC` | 0.55 | 59 |
| `ARC_RISE_FRAC` | 0.80 | 60 |
| `MIN_DISC_VIS` | 0.08 | 63 |
| `HORIZON_FADE` | 0.1 | 66 |
| `STAR_SPARSITY` | 47 | 150 |
| `STAR_COLOR` | `{255, 255, 255}` | 203 |
| `STAR_ALPHA_MAX` | 0.55 | 209 |
| `STAR_TWINKLE_CYCLE_BASE_BEATS`, `_SPAN_BEATS` | 16, 24 | 212-213 |
| `SKY_BANDS` | 4 | 246 |
| `BLAZE_MIN`, `BLAZE_SHARE` | 0.05, 0.35 | 253-255 |
| `BLAZE`, `BLAZE_LEAN` | `{255, 160, 60}`, `[0.4, 0.25, 0.1]` | 258-263 |

The disc (72-145), verbatim:

```rust
pub(crate) fn of(sky: &Sky, span: Range<u16>, top_wall_h: u16) -> Option<Self> {
    let e = sky.body();
    if e.altitude <= 0.0 { return None; }
    let night_gate = match e.kind { BodyKind::Sun => 1.0, BodyKind::Moon => sky.nightfall() };
    let vis = sky.transmission().disc * night_gate * (e.altitude / HORIZON_FADE).min(1.0);
    if vis < MIN_DISC_VIS { return None; }
    let run = window_run(span);
    let sweep_left = f32::from(run.start) + DISC_RADIUS_PX;
    let sweep_right = (f32::from(run.end) - DISC_RADIUS_PX).max(sweep_left);
    let cx = sweep_left + e.azimuth * (sweep_right - sweep_left);
    let horizon_y = f32::from(top_wall_h) * HORIZON_FRAC;
    let cy = horizon_y - e.altitude * (f32::from(top_wall_h) * ARC_RISE_FRAC);
    let (lit_frac, lit_right) = match e.kind {
        BodyKind::Sun => (1.0, true),
        BodyKind::Moon => (sky.moon_phase(), sky.moon_waxing()),
    };
    Some(Self { cx, cy, r: DISC_RADIUS_PX, vis, lit_frac, lit_right, body: e.kind })
}
pub(crate) fn hosted_by(&self, x: u16, w: u16) -> bool { self.cx >= f32::from(x) && self.cx < f32::from(x + w) }
fn at(&self, x: f32, y: f32) -> Option<DiscPart> {
    let (dx, dy) = (x - self.cx, y - self.cy);
    let dist = (dx * dx + dy * dy).sqrt();
    if dist <= self.r {
        if self.lit_frac >= 1.0 { return Some(DiscPart::Lit); }
        let terminator_x = (1.0 - 2.0 * self.lit_frac) * (self.r * self.r - dy * dy).max(0.0).sqrt();
        let toward_lit_limb = if self.lit_right { dx } else { -dx };
        Some(if toward_lit_limb >= terminator_x { DiscPart::Lit } else { DiscPart::Dark })
    } else if dist <= self.r + GLOW_PX {
        Some(DiscPart::Halo(1.0 - (dist - self.r) / GLOW_PX))
    } else { None }
}
fn halo_peak(&self) -> f32 { self.vis * GLOW_ALPHA * self.lit_frac }
```

`hosted_by` is called with the bay's `x` and `w` (:406). `cx`, `cy` are buffer
coordinates; `top_wall_h` is the wall band's height (`Wall.BandH`).

The stars (217-243), verbatim; `px`, `py` are absolute buffer cells:

```rust
fn star_exists(px: u16, py: u16) -> bool {
    let mut h = u64::from(px).wrapping_mul(crate::GOLDEN_GAMMA);       // 0x9e37_79b9_7f4a_7c15
    h ^= u64::from(py).wrapping_mul(crate::MURMUR64A_M);               // 0xc6a4_a793_5bd1_e995
    h = (h ^ (h >> 17)).wrapping_mul(crate::SPLITMIX64_M2); // 0x94d0_49bb_1331_11eb
    h.is_multiple_of(STAR_SPARSITY)
}
fn star_seed(px: u16, py: u16) -> u64 { u64::from(px).wrapping_mul(131) ^ u64::from(py).wrapping_mul(521) }
fn star_twinkle_cycle_ms(seed: u64) -> u64 {
    (STAR_TWINKLE_CYCLE_BASE_BEATS + seed % STAR_TWINKLE_CYCLE_SPAN_BEATS) * crate::anim::FULL_TICK_MS
}
fn star_twinkle(px: u16, py: u16, beat: Beat) -> bool {
    let now_ms = beat.ms();
    let seed = star_seed(px, py);
    let cycle_ms = star_twinkle_cycle_ms(seed);
    let phase = now_ms / cycle_ms;
    let hash = seed.wrapping_add(phase).wrapping_mul(crate::GOLDEN_GAMMA);
    (hash % 10) < 7
}
```

The tones, resolved once a frame (`SkyView::of`, 306-337):

```rust
let sky: Bands = std::array::from_fn(|k| look.glass_zenith.mix(look.glass_horizon, k as f32 / (SKY_BANDS - 1) as f32));
let disc = Disc::of(outlook.sky(), wall.span.clone(), wall.band_h);
let core = match disc.map_or(BodyKind::Sun, |d| d.body) {
    BodyKind::Sun => theme.lighting.sun_core,
    BodyKind::Moon => theme.lighting.moon_core,
};
let (vis, peak) = disc.map_or((0.0, 0.0), |d| (d.vis, d.halo_peak()));
let over = |c: Rgb, alpha: f32| sky.map(|s| blend_rgb(s, c, alpha));
let tone = |k: usize| peak * (k + 1) as f32 / f32::from(FALLOFF_TONES);      // FALLOFF_TONES = 3
stars: look.star_strength > 0.0,
star: over(STAR_COLOR, look.star_strength * STAR_ALPHA_MAX),
lit: over(core, vis),
dark: over(MOON_SHADOW, vis),
halo: sky.map(|s| std::array::from_fn(|k| blend_rgb(s, core, tone(k)))),
blaze: Blaze::of(look.golden_hour),                 // Some(golden_hour * 0.35) when golden_hour > 0.05
```

A cell's color before the blaze (`PaneSky::colour`, 429-468, at 1x, fireworks
left out); `gy` is the glass row, `(x, y)` the absolute cell:

```text
share = HorizonShare(gy, glassH)                  // atmosphere.rs:418, Go sky.HorizonShare
i     = light.Nearest(share * 3, x, y)            // dither::nearest
if the bay hosts the disc:
    at(x, y) == Lit  -> lit[i];  Dark -> dark[i]
    Halo(f): k = round(f * 3); k > 0 -> halo[i][k-1]
if stars && gy < ClearRows(glassH) && starExists(x, y) && starTwinkle(x, y, beat) -> star[i]
band -> sky[i]
```

Then the window takes `blaze.over(color)` for every cell (:355-360):
`blend(cur.r, 255, s*0.4), blend(cur.g, 160, s*0.25), blend(cur.b, 60, s*0.1)`
with `s = golden_hour * 0.35` (`blend` is Go's per-channel `pix.Blend`).

Tests to port: the_horizon_dithers_no_deeper_than_the_last_band :480,
a_star_twinkles_only_on_beats_across_its_cycle_range :492,
a_discs_visibility_never_pops_minute_by_minute :516 (Clear only; the wall
`0..96`, band 40), a_suns_disc_fades_monotonically_toward_the_horizon :547,
a_moon_shows_only_when_up_and_fades_in_after_dusk :570,
the_window_sky_lights_stars_only_when_the_night_is_clear :718,
a_window_shows_its_pane_s_sky_under_the_blaze :727,
the_window_sky_paints_only_its_resolved_tones :755, the_sky_is_flat_at_its_ends
:800. the reference's helper days (`localclock::on_day`) are Go sky's test helpers:
zone `+5:45`, day 0 = 2026-01-02 (internal/scene/sky/helpers_test.go:10-21);
copy them into `outside`'s tests.

## 6. clouds.rs: the masses

Ported: the masses, their lobes, lighting, rasters, closing, despeckle and the
row-sky mix. Not ported: `deck`, `DeckKind`, `heaviness`, `tower`, the drift
wrap (`drifted_west`, `wrap_period`, `Layer::pace`), `draw_ahead`, storm grey,
strikes and bolts, virga, flash rings. With no weather, `heaviness = 0`,
`storm = 0`, `diffuse = false`, `rain = 0`.

### 6.1 Shapes (23-407), verbatim

```rust
fn noise(seed: u64, x: f32) -> f32 {        // :23; Go: float32(rng.Draw(seed, uint64(int64(k)))%1000)/1000
    let i = x.floor();
    let f = Smoothstep.apply(x - i);          // t clamped to 0..1, t*t*(3-2t)
    let at = |k: f32| (crate::splitmix_draw(seed, k as i64 as u64) % 1000) as f32 / 1000.0;
    at(i) + (at(i + 1.0) - at(i)) * f
}
fn extent(lobes) -> (f32, f32) { fold (min(l.x - l.r), max(l.x + l.r)) }
fn top(&self) -> f32 { min over lobes of l.y - l.r }
fn base_at(&self, x: f32) -> f32 {
    let local = (x - self.anchor) / BASE_WAVER_PERIOD;           // anchor = extent().0
    self.base + BASE_WAVER * noise(self.seed, local) - BASE_WAVER / 2.0
}
fn solid(&self, x: f32, y: f32) -> bool {
    if y > self.base_at(x) { return false; }
    if lobes.iter().any(|l| { let (dx, dy) = (x - l.x, y - l.y); dx * dx + dy * dy <= l.r * l.r }) { return true; }
    if lobes.iter().any(|l| y >= l.y && (x - l.x).abs() <= l.r * (1.0 - SKIRT * (y - l.y) / l.r)) { return true; }
    let (mut above, mut below) = (false, false);
    for l in lobes {
        let dx = x - l.x;
        if dx.abs() < l.r {
            let half = (l.r * l.r - dx * dx).sqrt();
            above |= y - CREASE < l.y + half && l.y + half < y;
            below |= y < l.y - half && l.y - half < y + CREASE;
        }
    }
    above && below
}
fn inside(&self, x: f32, y: f32) -> bool { self.solid(x, y) || (self.solid(x - SLIT, y) && self.solid(x + SLIT, y)) }
fn height(&self, x: f32, y: f32) -> f32 {
    let acc: f32 = lobes.iter().filter_map(|l| {
        let (dx, dy) = (x - l.x, y - l.y);
        let h = l.r * l.r - dx * dx - dy * dy;
        (h > 0.0).then(|| { let e = DOME_EASE * l.r; expf(SMOOTH * ((h + e * e).sqrt() - e)) })
    }).sum();
    if acc > 0.0 { logf(acc) / SMOOTH } else { 0.0 }
}
fn cumulus(r: &mut Rng, cx: f32, base: f32, width: f32, height: f32) -> Vec<Lobe> {   // :295
    let mut lobes = Vec::new();
    for _ in 0..1 + usize::from(r.u() < CROWN_SECOND) {
        let rad = width * r.between(CROWN_R.0, CROWN_R.1);
        lobes.push(Lobe { x: cx + width * r.between(CROWN_SWAY.0, CROWN_SWAY.1), y: base - height + rad * CROWN_SIT, r: rad });
    }
    for side in [-1.0, 1.0] {
        for _ in 0..1 + (r.u() * FLANK_MORE) as usize {
            let rad = width * r.between(FLANK_R.0, FLANK_R.1);
            let x = cx + side * width * r.between(FLANK_REACH.0, FLANK_REACH.1);
            lobes.push(Lobe { x, y: base - rad * r.between(FLANK_SINK.0, FLANK_SINK.1), r: rad });
        }
    }
    let n = ((width / SKIRT_PITCH) as usize).max(SKIRT_LOBES_MIN);
    for i in 0..n {
        let rad = width * r.between(SKIRT_R.0, SKIRT_R.1);
        let x = cx - width * SKIRT_FROM + width * SKIRT_SPAN * (i as f32 + r.u() * SKIRT_JITTER) / n as f32;
        lobes.push(Lobe { x, y: base - rad * SKIRT_SIT, r: rad });
    }
    lobes
}
fn cauliflower(lobes: Vec<Lobe>, seed: u64) -> Vec<Lobe> {     // :391
    let mut r = Rng::new(seed);
    let mut out = lobes.clone();
    for l in lobes.iter().filter(|l| l.r >= BUMP_FROM) {
        for _ in 0..2 + usize::from(r.u() < BUMP_THIRD) {
            let a = PI * r.between(BUMP_ARC.0, BUMP_ARC.1);
            let b = l.r * r.between(BUMP_R.0, BUMP_R.1);
            out.push(Lobe { x: l.x + cosf(a) * (l.r - b * BUMP_INSET), y: l.y + sinf(a) * (l.r - b * BUMP_INSET), r: b });
        }
    }
    out
}
```

the reference's `Rng` (lib.rs:134-160) is Go's `rng.Stream` exactly: `u()` is `U()`,
`between(a, b)` is `Between(a, b)`, `draw()` is `Draw()`; `splitmix_draw` is
`rng.Draw`. Draws happen in the order written; keep it.

| Constant | Value | Line |
|---|---|---|
| `BASE_WAVER`, `BASE_WAVER_PERIOD` | 1.2, 5.0 | 248-249 |
| `SKIRT`, `CREASE`, `SLIT` | 0.3, 1.5, 2.0 | 251-255 |
| `BUMP_FROM` | 3.5 | 257 |
| `DOME_EASE`, `SMOOTH`, `RELIEF`, `CLOSE` | 0.3, 3.0, 0.5, 1.0 | 260-266 |
| `CROWN_SECOND`, `CROWN_R`, `CROWN_SWAY`, `CROWN_SIT` | 0.5, (0.26, 0.36), (-0.18, 0.18), 0.9 | 271-274 |
| `FLANK_MORE`, `FLANK_R`, `FLANK_REACH`, `FLANK_SINK` | 2.0, (0.14, 0.24), (0.22, 0.46), (0.4, 0.8) | 278-281 |
| `SKIRT_PITCH`, `SKIRT_LOBES_MIN`, `SKIRT_R`, `SKIRT_FROM`, `SKIRT_SPAN`, `SKIRT_JITTER`, `SKIRT_SIT` | 3.0, 2, (0.12, 0.2), 0.45, 0.9, 0.6, 0.6 | 286-292 |
| `BUMP_THIRD`, `BUMP_ARC`, `BUMP_R`, `BUMP_INSET` | 0.5, (1.1, 1.9), (0.3, 0.45), 0.4 | 384-387 |
| `DECK_SEED`, `GLOW_SEED`, `SHADE_SEED` | 0x0c10_0d5e, 0x617, 0x1b5b | 411-413 |
| `CITY_GLOW`, `CITY_GLOW_STEP` | `{104, 74, 62}`, 0.16 | 631-636 |
| `GLOW_NIGHT`, `GLOW_GRAIN`, `GLOW_SHARE` | 0.5, 9.0, 0.5 | 639-641 |
| `LIGHT_STEPS` | 16.0 | 782 |
| `RIM_DEPTH` | 1.5 | 1499 |
| `SHADE_CLIMB`, `SHADE_CLIMB_OCTAVES` | 0.12, [(0.22, 2.3, 40.0), (0.14, 6.1, 13.0)] | 1544-1545 |
| `LIT_CUT`, `BODY_CUT` | (0.55, 0.12), (0.05, 0.1) | 1548-1549 |
| `FULL_DAY_ALTITUDE` | 0.3 | 1557 |
| layer `sky_mix` | far 0.55, mid 0.25, near 0.0 | 55-61 |

the reference's scattered (clear) deck, for scale (447-448): far masses 5-8 units wide,
2.5-3.5 tall, base at 0.20 of the glass; near 11-16 wide, 5-7 tall, base 0.36.

### 6.2 The light (512-681, 878-896)

| | dir | z | rim | occlude | tones (lit, body, shade) |
|---|---|---|---|---|---|
| `DAY` (:525) | (-0.35, -1.0) | 0.8 | 0.0 | 0.5 | {255,251,242}, {231,235,243}, {176,189,214} |
| `SUNSET` (:548) | (-1.0, 0.15) | 0.35 | 0.22 | 0.15 | {255,194,146}, {222,168,168}, {122,100,146} |
| `NIGHT` (:571) | (0.55, -1.0) | 0.3 | 0.1 | 0.5 | {178,188,214}, {66,74,98}, {34,38,56} |

```rust
fn mixed(day: f32, sunset: f32, night: f32) -> Lighting {        // :662
    let total = (day + sunset + night).max(f32::EPSILON);
    let (sw, nw) = (sunset / total, night / total);
    let lerp = |d: f32, s: f32, n: f32| d + (s - d) * sw + (n - d) * nw;
    let tone = |i: usize| {
        let ds = DAY.tones[i].mix(SUNSET.tones[i], sw / (1.0 - nw).max(f32::EPSILON));
        ds.mix(NIGHT.tones[i], nw)
    };
    Lighting { dir: (lerp(DAY.dir.0, SUNSET.dir.0, NIGHT.dir.0), lerp(DAY.dir.1, SUNSET.dir.1, NIGHT.dir.1)),
               z: lerp(DAY.z, SUNSET.z, NIGHT.z), rim: lerp(DAY.rim, SUNSET.rim, NIGHT.rim),
               occlude: lerp(DAY.occlude, SUNSET.occlude, NIGHT.occlude), tones: [tone(0), tone(1), tone(2)] }
}
// keyed (:878), the weather left out:
let night = match body.kind { Sun => 1.0 - ease(body.altitude / FULL_DAY_ALTITUDE), Moon => 1.0 };
light.night  = quantize(night, LIGHT_STEPS);                       // (v.clamp(0,1) * 16).round() as u8
light.sunset = quantize(golden_hour(sky), LIGHT_STEPS);            // Go sky.GoldenHour
// plan (:909-912):
let night = light.night / 16; let sunset = light.sunset / 16;
let day = (1.0 - night - sunset).max(0.0);
let lighting = Lighting::mixed(day, sunset, night);
```

`f32::EPSILON` is 1.1920929e-07 (Go `0x1p-23`), not `math.SmallestNonzeroFloat32`.

### 6.3 A mass's bands (1046-1092, 1331-1390)

```rust
fn draw(&self, m: &Mass, glass_h: f32) -> MassRaster {     // at d = 1
    let k = 1;                                              // (CLOSE * d).round().max(1)
    let (west, east) = m.extent();
    let x0 = (west - SLIT).floor() as i32 - k;
    let x1 = (east + SLIT).ceil() as i32 + k;
    let y0 = m.top().min(0.0).floor() as i32 - k;
    let y1 = glass_h.ceil() as i32;
    // cell i at unit ((x0 + i % w) as f32 + 0.5, (y0 + i / w) as f32 + 0.5)
    let raw = cells.map(|(x, y)| m.shows() && m.inside(x, y));
    let solid = erode(&dilate(&raw, w, h, k), w, h, k);
    let bands = cells.map(|i| solid[i].then(|| self.band(m, x, y)));   // no far fill: heaviness 0
    MassRaster { x0, y0, w, h, bands }
}
fn band(&self, m: &Mass, x: f32, y: f32) -> Band {
    const E: f32 = 0.25;
    let hc = m.height(x, y);
    let at = |sx: f32, sy: f32| { let h = m.height(sx, sy); if h > 0.0 { h } else { hc } };
    let gx = (at(x + E, y) - at(x - E, y)) / (2.0 * E);
    let gy = (at(x, y + E) - at(x, y - E)) / (2.0 * E);
    let (nx, ny, nz) = (-gx, -gy, RELIEF);
    let nn = (nx * nx + ny * ny + nz * nz).sqrt();
    let Lighting { dir: (lx, ly), z: lz, rim, occlude, .. } = self.lighting;   // never diffuse here
    let ln = (lx * lx + ly * ly + lz * lz).sqrt();
    let mut v = (nx * lx + ny * ly + nz * lz) / (nn * ln);
    let t = (m.base_at(x) - y) / (m.base - m.top()).max(1.0);
    let col = x - m.anchor;
    let climb = SHADE_CLIMB + SHADE_CLIMB_OCTAVES.iter()
        .map(|&(amp, freq, phase)| amp * noise(SHADE_SEED, col * freq + phase)).sum::<f32>();
    v -= occlude * (1.0 - t / climb).max(0.0);                                // storm 0
    let cuts = (LIT_CUT.0 + rim, BODY_CUT.0);                                  // heaviness 0
    let mut band = if v > cuts.0 { Band::Lit } else if v > cuts.1 { Band::Body } else { Band::Shade };
    if band == Band::Shade && t >= climb { band = Band::Body; }
    if band == Band::Lit && rim > 0.01 {
        let l = (lx * lx + ly * ly).sqrt().max(f32::EPSILON);
        if m.inside(x + lx / l * RIM_DEPTH, y + ly / l * RIM_DEPTH) { band = Band::Body; }
    }
    band
}
```

`Band` order is Lit 0, Body 1, Shade 2 (tones index). `morph` (1613-1637): a
horizontal pass then a vertical one, each cell `any` (dilate) or `all` (erode)
of the window `along-k ..= along+k` clipped to the grid. `despeckle`
(1641-1669): from a snapshot, a cell whose mass's 4-neighbors number at least 3
and none share its band takes the band most of them have; a tie goes to the later
of Lit, Body, Shade (Rust's `max_by_key` returns the last of equal maxima).

### 6.4 Painting a window (1191-1298)

```text
grid = cols x rows of the view's glass box (mullion and transom included), each cell (band, mass) or none
for each mass, far first then nearer (later covers): lay its raster at its column
despeckle(grid)
clouded[gy] = any cell of row gy covered
row_sky[gy] = the average (integer division per channel of u32 sums) of what the view's glass cells
              of row gy show, those front fills left out, rows not clouded left out
for each glass cell (x, gy), front not standing:
    if covered by (band, m):
        tone = tones[band]                                  // mixed(...).tones
        if band == Shade && night > GLOW_NIGHT && noise(GLOW_SEED, xu / GLOW_GRAIN) > GLOW_SHARE:
            tone = tone.mix(CITY_GLOW, CITY_GLOW_STEP)      // xu = x + 0.5 - axis.Start
        color = tone.mix(row_sky[gy] or the cell's own, layer.sky_mix)   // memoize on (tone, sky, layer)
```

`mixed(1, 0, 0)` is `DAY` through two `Mix(…, 0)` calls: compare against it,
never the literals, as an OKLab round trip may move a channel by one.

## 7. gopsutil v4.26.10

- `go list -m -json github.com/shirou/gopsutil/v4@v4.26.10`: released
  2026-10-24, go 1.26.0; requires `github.com/ebitengine/purego v0.11.2`,
  `github.com/tklauser/go-sysconf v0.4.0`, `golang.org/x/sys v0.48.0` (ours
  already), and for other systems `yusufpapurcu/wmi`, `lufia/plan9stats`,
  `power-devops/perfstat`; `go mod tidy` lists what our import needs as
  indirect.
- `cpu.TimesStat` (cpu/cpu.go), verbatim:
  ```go
  type TimesStat struct {
  	CPU       string  `json:"cpu"`
  	User      float64 `json:"user"`
  	System    float64 `json:"system"`
  	Idle      float64 `json:"idle"`
  	Nice      float64 `json:"nice"`
  	Iowait    float64 `json:"iowait"`
  	Irq       float64 `json:"irq"`
  	Softirq   float64 `json:"softirq"`
  	Steal     float64 `json:"steal"`
  	Guest     float64 `json:"guest"`
  	GuestNice float64 `json:"guestNice"`
  }
  ```
  Seconds. `Total()` is deprecated ("Please do not use this internal function")
  and adds Guest and GuestNice; gopsutil's own percent subtracts them again on
  Linux (`getAllBusy`). Sum the fields yourself (decision 5).
- `func Times(percpu bool) ([]TimesStat, error)`;
  `func TimesWithContext(ctx context.Context, percpu bool) ([]TimesStat, error)`.
  With `percpu == false`, one row (`"cpu-total"` on darwin, `"cpu"` on Linux).
- Linux (cpu_linux.go:105-140): reads the first line of `/proc/stat`
  (`HOST_PROC` honored); on a read error it returns `[]TimesStat{}, nil`: an
  empty result with no error is a failed read.
- darwin (cpu_darwin.go:63-76, 175-196): `common.NewSystemLib()` opens the
  System library through purego (no cgo) on every call, then
  `host_statistics(HOST_CPU_LOAD_INFO)`; a failure is
  `fmt.Errorf("host_statistics error=%d", status)`. It fills User, System, Nice,
  Idle; Iowait and the rest stay 0.
- The package's `init()` (cpu.go) calls `Times(false)` and `Times(true)` once,
  in every binary that links it: keep the import inside `internal/cpu`, and
  link it only from `cmd/tuios-agent-floor`.

## 8. tuios-agent-floor: the names the slice builds on (7a564a2)

| Name | Where | Note |
|---|---|---|
| `sky.At`, `Sky`, `Body`, `BodyKind` (`Sun`, `Moon`), `Light`, `Transmission`, `MoonPhase`, `MoonWaxing`, `Nightfall` | internal/scene/sky/sky.go:12-322 | `At` takes a `Policy` until Task 1 |
| `sky.Tones` (`GlassHorizon`, `GlassZenith`, `Darkness`, `GoldenHour`, `StarStrength`, `GroundTint`, `GlassVeil`), `Moment{Sky, Tones, Altitude, Timing}`, `Resolve`, `ResolveTones`, `GoldenHour`, `HorizonShare` | sky/tones.go:35-264 | |
| `TransmissionOf`, `cityBounce`, `weatherGroundTint`, `Weather` | sky/weather.go, tones.go | the fixture presets kept |
| sky test helpers `testZone`, `dayZero`, `onDay`, `atHour`, `normal`, `clockFull` | sky/helpers_test.go | |
| `clock.Motion` (`Full`, `Calm`, `Still`), `Beat.MS`, `IsRest`, `Motion`, `WallMS`, `FullTick(MS)`, `CalmTick(MS)`, `Timing{Now, Beat}`, `FlashSchedule` | clock/motion.go | FlashSchedule goes in Task 1 |
| `light.Nearest`, `Step`, `FalloffTones = 3`, `Period = 4`, `DitheredOf`, `MapDithered` | light/dither.go:19-112 | |
| `pix.RGB.Mix` (OKLab, t clamped), `Ramp(int)`, `pix.Blend` (rounds half away, saturates), `Buffer` | pix/oklab.go:103-205, blend.go | |
| `rng.GoldenGamma`, `SplitMix64`, `Draw(seed, n)`, `NewStream`, `Stream.Draw/U/Between` | rng/rng.go | = the reference's `splitmix_draw`, `Rng` |
| `layout.WindowBay{X, W, Idx}`, `Span()`, `Panes()`, `GlassBox(rows)`; `WindowRun`, `WindowRows`, `GlassRows`, `WindowFrame`, `WindowPosts`, `Pct`, `Span{Start, End}`, `Len`, `Bounds`, `Size` | layout/windows.go:46-206, geometry.go | |
| `Scene.WallBandH`, `WallSpan`, `WindowBays`, `WindowPanes`, `TextArea` | layout/scene.go:159-168, chrome.go:50-81 | |
| `paint.wall{span, bandH, bays}`, `wallOf`, `paintGroundAndWalls`, `paintWindows`, `carpetOf`, `fill` | paint/background.go:25-110 | |
| `paint.Context`, `Frame` | paint/frame.go:19-117 | windows painted before the spills and the neon halo |
| `art.Pack`, `manifest`, `loadPack`, `buildPieces`, `readFrames`, `Sprite`, `Recolored`, `indexedFrame`, `Palette.IndexOf/Get` | art/pack.go, frame.go, palette.go | |
| `theme.OfficeColors.BuildingDark/BuildingLight/CityLitWindows/CityDarkWindow`, `LightingColors.TwilightA/SunCore/MoonCore`, `Surface.WindowFrame` | theme/generated.go:43-74 | |
| `scene.Input`, `Engine`, `NewEngine`, `contextOf`, `momentOf`, `altitude`, `placeOf` | scene/engine.go:37-372 | |
| engine tests: `references`, `reference.input`, `rendered`, `referenceMask`, `paintedOverGlass`, `inputAt`, `BenchmarkRender` (226×148) | scene/engine_test.go:37-437 | the mask is every glass pixel that differs between black and white glass |
| `refimg.SampleScene(now, desks, n)` | internal/refimg/sample.go | |
| `tui.Live`, `Office`, `NewOffice`, `Paint`, `Need` (55×24) | tui/office.go:20-130 | |
| tui tests: `testPainter`, `liveOffice`, `bundled`, `testCols = 140`, `testRows = 43` | tui/office_test.go, live_test.go, card_test.go | |
| `App.paint` (a pause holds `now` at `frozenAt`), `FrameInterval = 1s/30` | tui/app.go:25, 379-408 | |
| cmd: `options`, `parseOptions`, `office{term, pack, start, now}`, `show`, `awaited`, `doneWait = 1s`, `TestFlagsAreGone`, `TestTheUsageNamesTheFourFlags` | cmd/tuios-agent-floor/main.go, main_test.go:285-315 | |
| `panics.Run(do, then)`, `panics.Error` | internal/panics/panics.go | a recovered panic arrives as `*panics.Error` |
| snap: `run`, `--cols/--rows/--theme/--weather/--at/--agents`, `expected`, `written` | cmd/snap/main.go, main_test.go | |

## 9. Measured at 7a564a2

From a throwaway overlay test (not committed), `layout.Compute(layout.Full(w, h), nil, layout.FloorSeed(0))`:

| Scene px | Wall span | band | rows | glass | run | axis | clear rows | bays (X, W) |
|---|---|---|---|---|---|---|---|---|
| 55×46 (`Need`) | 0..55 | 16 | 1..15 | 12 | 3..53 | 4..27 | 5 | (3, 25) |
| 80×46 | 0..80 | 16 | 1..15 | 12 | 3..78 | 4..52 | 5 | (3, 23), (29, 24) |
| 100×78 | 0..100 | 19 | 1..18 | 15 | 3..98 | 4..72 | 6 | (3, 33), (39, 34) |
| 140×84 (140×43 cells) | 0..140 | 21 | 1..20 | 17 | 3..138 | 4..112 | 6 | (3, 25), (31, 25), (59, 25), (87, 26) |
| 168×116 | 0..168 | 30 | 1..29 | 26 | 3..166 | 4..140 | 10 | (3, 25) … (115, 26), five |
| 226×148 | 0..226 | 40 | 1..39 | 36 | 3..224 | 4..198 | 13 | seven, the last (173, 26) |

The glass's top row is 2 in every case. Twelve references are 100×78, 168×116 and
226×148 (`refimg/testdata`). The clouds' slice width at 140×84 is 108 / 40 = 2.7
columns; at `Need` 23 / 40.

## 10. Go hazards

- **A nil pointer in an interface is not a nil interface.** `outside.Input.City`
  and `.Clouds` are interfaces: assign a `*skyline.Strip` or `*clouds.Layer` only
  when it is not nil, and make `(*Strip).At` and `(*Layer).Paint` safe on a nil
  receiver anyway.
- revive `unused-parameter` is on: a callback that ignores an argument names it `_`.
- gosec G115 flags integer conversions that may overflow (`uint64` to `int64`,
  `int` to `uint32`): prefer arithmetic that needs none (`Truncate` for the axis);
  where one is needed, a one-line `//nolint:gosec // <why it cannot overflow>`, as
  clock/motion.go:140 and paint/background.go:59 do.
- gocritic `hugeParam` (80 bytes) and `rangeValCopy` (128): pass a `mass` or
  `Stand` by pointer and range big slices by index.
- gocyclo 15: `Skyline::of`, `draw`, `band` and `Paint` each want two or three
  helpers in Go.
- `unused` flags an unexported field nobody reads: Task 2's `depth` holds only
  `bandPct` and `altitudePct`; Task 3 adds the rest with their readers.
- goconst (3 uses of a 3-char string) and misspell (US) run on non-test code.
- wrapcheck: wrap gopsutil's errors (`fmt.Errorf("reading the CPU times: %w", err)`);
  errors of `tuios-agent-floor/*` packages need no wrap. err113: a sentinel
  (`errNoTimes = errors.New("read no CPU times")`) for the empty result.
- `time.Time.Truncate` strips the monotonic reading, so a slice start compares
  by the wall clock; `Before`/`After` between two times that both carry a
  monotonic reading use it.
- float32 throughout the ported math: write `float32(math.Sqrt(float64(v)))`
  helpers once per package (sky has `sin32`, `cos32`), as the Rust uses `f32` and
  `libm::expf`/`logf`.
- `Mix(c, 0)` is an OKLab round trip, not `c`: tests compare against the same
  expression, never the literal.
- Twinkling stars change glass pixels from one Full beat to the next at night: a
  test that compares whole frames across beats or tiers at night must compare
  outside the glass, use a day hour, or `clock.Still`.
