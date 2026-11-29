package figure

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The reference's tables, as its source spells them.
var (
	wantOutfits = []string{
		"eee1c6/4a2b3d", "c97b5e/6b573d", "c9a24b/4a5234", "8a2c36/5a4e42",
		"d77a61/27334a", "b89968/3d2a1f", "a54f2c/cdc0a3", "e0907c/3a322e",
		"a4b595/33363d", "9bb5c8/3c4452", "a290b0/3c2a1e", "3f614c/7a6748",
		"3e7a85/c7b696", "3f4a75/8a847a", "6b84a0/2a334a", "47695a/b8ae95",
	}
	wantHairs = []string{"140a06", "2a1a0e", "523210", "8a5a36", "c7a34a", "d86832", "7a3210", "a8a8b0"}
	wantSkins = []string{"f4c79a", "e0a870", "b88050", "8a5a36", "c89a64"}
	wantCaps  = []string{"ececec", "2f6fde", "58d068", "f5e04a", "e060c8"}
)

// idOf is the id of the session a transcript at path is, as the reference's
// from_transcript_path.
func idOf(path string) agent.ID { return agent.FromParts("claude-code", path) }

func makeSlot(id agent.ID, state agent.Activity) *agent.Slot {
	epoch := time.Unix(0, 0)
	return &agent.Slot{
		ID: id, Source: "claude-code", Cwd: "/x", Label: agent.CwdDerived("x"), State: state,
		StateStartedAt: epoch, CreatedAt: epoch, ArrivedAt: &epoch, LastEventAt: epoch,
		Desk: &agent.FloorDesk{},
	}
}

func makeSlotCwd(path, cwd string, unknown bool) *agent.Slot {
	s := makeSlot(idOf(path), agent.IdleActivity())
	s.Cwd, s.UnknownCwd = cwd, unknown
	return s
}

func hexOf(c pix.RGB) string { return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) }

func outfitOf(o Overrides) string { return hexOf(o.Shirt) + "/" + hexOf(o.Pants) }

// pickOf is the entry of table an index of any size picks, by big numbers.
func pickOf(table []string, n, by uint64) string {
	q := new(big.Int).Quo(new(big.Int).SetUint64(n), new(big.Int).SetUint64(by))
	return table[new(big.Int).Mod(q, big.NewInt(int64(len(table)))).Int64()]
}

// seedOf is the basename seed, by big numbers: h*131 + b over the bytes of name,
// then splitmix64's finalizer.
func seedOf(name string) uint64 {
	word := new(big.Int).Lsh(big.NewInt(1), 64)
	h := new(big.Int)
	for i := range len(name) {
		h.Add(h.Mul(h, big.NewInt(131)), big.NewInt(int64(name[i])))
		h.Mod(h, word)
	}
	for _, step := range []struct {
		shift uint
		times string
	}{{30, "bf58476d1ce4e5b9"}, {27, "94d049bb133111eb"}, {31, "1"}} {
		m, _ := new(big.Int).SetString(step.times, 16)
		h.Xor(h, new(big.Int).Rsh(h, step.shift))
		h.Mod(h.Mul(h, m), word)
	}
	return h.Uint64()
}

// manyIDs are ids small and large, past what an int64 holds among them.
func manyIDs() []agent.ID {
	const low, high = 1000, 5000
	ids := make([]agent.ID, 0, low+high+8)
	ids = append(ids, 0, 1, 1<<31, 1<<32, 1<<63-1, 1<<63, 1<<63+1, math.MaxUint64)
	for n := range uint64(low) {
		ids = append(ids, agent.ID(n))
	}
	r := rand.New(rand.NewPCG(6, 6))
	for range high {
		ids = append(ids, agent.ID(r.Uint64()))
	}
	return ids
}

func TestTheTablesAreTheReferences(t *testing.T) {
	outfits, hairs, skins, capInks := officeLooks().Outfits, officeLooks().Hairs, officeLooks().Skins, officeLooks().CapInks
	if len(outfits) != 16 || len(hairs) != 8 || len(skins) != 5 || len(capInks) != 5 {
		t.Fatalf("%d outfits, %d hairs, %d skins, %d caps", len(outfits), len(hairs), len(skins), len(capInks))
	}
	for i, o := range outfits {
		if got := hexOf(o.Shirt) + "/" + hexOf(o.Pants); got != wantOutfits[i] {
			t.Errorf("outfit %d is %s, want %s", i, got, wantOutfits[i])
		}
	}
	for _, c := range []struct {
		name string
		got  []pix.RGB
		want []string
	}{{"hair", hairs, wantHairs}, {"skin", skins, wantSkins}, {"cap", capInks, wantCaps}} {
		for i, rgb := range c.got {
			if hexOf(rgb) != c.want[i] {
				t.Errorf("%s %d is %s, want %s", c.name, i, hexOf(rgb), c.want[i])
			}
		}
	}
}

func TestAnAgentsColorsFollowItsIDAndItsWorkingDirectory(t *testing.T) {
	for _, id := range manyIDs() {
		n := uint64(id)
		s := makeSlot(id, agent.IdleActivity())
		s.UnknownCwd = true
		o := OverridesOf(s, officeLooks())
		if got, want := outfitOf(o), pickOf(wantOutfits, n, 1); got != want {
			t.Fatalf("id %s wears %s, want %s", id, got, want)
		}
		if got, want := hexOf(o.Hair), pickOf(wantHairs, n, 7); got != want {
			t.Fatalf("id %s has hair %s, want %s", id, got, want)
		}
		if got, want := hexOf(o.Skin), pickOf(wantSkins, n, 13); got != want {
			t.Fatalf("id %s has skin %s, want %s", id, got, want)
		}
		if got, want := hexOf(CapInk(id, officeLooks().CapInks)), pickOf(wantCaps, n, 1); got != want {
			t.Fatalf("a team led by %s wears %s, want %s", id, got, want)
		}

		name := fmt.Sprintf("repo-%d", n)
		s.Cwd, s.UnknownCwd = "/work/"+name, false
		in := OverridesOf(s, officeLooks())
		if got, want := outfitOf(in), pickOf(wantOutfits, seedOf(name), 1); got != want {
			t.Fatalf("%s is worn in %s, want %s", got, name, want)
		}
		if in.Hair != o.Hair || in.Skin != o.Skin {
			t.Fatalf("id %s changes hair or skin with its directory", id)
		}
	}
}

// The seeds are what an implementation of its own gives (Python's integers and
// its str.lower, which follows Unicode's SpecialCasing as Rust's does).
func TestAnOutfitsSeedIsTheDirectorysNameInLowercase(t *testing.T) {
	const long = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx" // 80
	for _, c := range []struct {
		cwd  string
		want uint64
	}{
		{"a", 0xaeff7d4b5b72ec99},
		{"/demo/api", 0x9d06d409c50df839},
		{"/other/API/", 0x9d06d409c50df839},
		{"/other/api/.", 0x9d06d409c50df839},
		{"/home/me/src/office", 0x4125abcc321eb45f},
		{"/w/a-repository-with-a-long-name", 0xeb10569a973390a0},
		{"/w/Überbau", 0x75a7fcea716fe7ed},
		{"/w/İstanbul", 0x2c59f9bb7692013c},
		{"/w/ΟΔΟΣ", 0x573ab4a105344d8},
		{"/w/Склад", 0x21240b6aeecff7aa},
		// what the wire's display-safe name keeps of it
		{"/w/ap\x07i", 0x9d06d409c50df839},
		{"/w/ap\u202ei", 0x9d06d409c50df839},
		{"/w/" + long + "abc", 0x9339e57f990e009c},
		{"/w/" + long + "xyz", 0x9339e57f990e009c},
	} {
		s := makeSlotCwd("/p/aaaa.jsonl", c.cwd, false)
		if got := OutfitSeed(s); got != c.want {
			t.Errorf("%q seeds %#x, want %#x", c.cwd, got, c.want)
		}
		if s.UnknownCwd = true; OutfitSeed(s) != uint64(s.ID) {
			t.Errorf("%q, unknown, seeds %#x, want the id", c.cwd, OutfitSeed(s))
		}
	}
	for _, cwd := range []string{"", "/", "//", ".", "/repo/..", "/w/\x07", "/w/\u202e", "/w/.\x07.", "/w/\x07."} {
		if s := makeSlotCwd("/p/aaaa.jsonl", cwd, false); OutfitSeed(s) != uint64(s.ID) {
			t.Errorf("%q names nothing and seeds %#x, want the id", cwd, OutfitSeed(s))
		}
	}
}

// Port of S/sim/mod.rs.
func TestACwdBasenameDecidesItsOutfitWhereverItIsCheckedOut(t *testing.T) {
	one := makeSlotCwd("/p/aaaa.jsonl", "/Users/someone/work/app", false)
	two := makeSlotCwd("/p/bbbb.jsonl", "/tmp/elsewhere/APP", false)
	if OutfitSeed(one) != OutfitSeed(two) {
		t.Errorf("%#x and %#x", OutfitSeed(one), OutfitSeed(two))
	}
}

// Rust's str::to_lowercase: İ keeps its dot, and a sigma that ends a word is ς.
func TestLowercaseIsTheReferences(t *testing.T) {
	for s, want := range map[string]string{
		"":          "",
		"aZ-09_":    "az-09_",
		"ÉÀẞ":       "éàß",
		"İ":         "i\u0307",
		"ΟΔΟΣ":      "οδος",
		"Σ":         "σ",
		"1Σ":        "1σ",
		"ΑΣΒ":       "ασβ",
		"ΑΣΣ":       "ασς",
		"ΑΣ1":       "ας1",
		"ΑΣ Β":      "ας β",
		"ΑΣ-Β":      "ας-β",
		"ΑΣ.Β":      "ασ.β",
		"ΑΣ:Β":      "ασ:β",
		"ΑΣ'Β":      "ασ'β",
		"A\u0301Σ":  "a\u0301ς",
		"ΑΣ\u0301":  "ας\u0301",
		"ΑΣ\u0301Β": "ασ\u0301β",
		"aΣ":        "aς",
		"ΑΣ\u20ddΒ": "ασ\u20ddβ",
		"ΑΣ\u00adΒ": "ασ\u00adβ",
		"ΑΣ^Β":      "ασ^β",
		"ʰΣ":        "ʰσ",
		"ǅΣ":        "ǆς",
		"ªΣ":        "ªς",
		"ⅠΣ":        "ⅰς",
	} {
		if got := lower(s); got != want {
			t.Errorf("%+q is %+q, want %+q", s, got, want)
		}
	}
	// the punctuation that stands within a word
	for _, p := range "'.:\u00b7\u0387\u055f\u05f4\u2018\u2019\u2024\u2027\ufe13\ufe52\ufe55\uff07\uff0e\uff1a" {
		if got, want := lower("ΑΣ"+string(p)+"Β"), "ασ"+string(p)+"β"; got != want {
			t.Errorf("%+q is %+q, want %+q", p, got, want)
		}
	}
	for _, p := range " -,;!?/\"()" {
		if got, want := lower("ΑΣ"+string(p)+"Β"), "ας"+string(p)+"β"; got != want {
			t.Errorf("%+q is %+q, want %+q", p, got, want)
		}
	}
}

// Port of S/pixel_painter/tests.rs.
func TestABackTurnedDeskShowsThePosesOwnBackView(t *testing.T) {
	for _, c := range []struct{ base, want poseName }{
		{poseSeated, poseSeatedBack},
		{poseTyping, poseTypingBack},
		// A pose with no back view of its own falls back to the still one
		// rather than showing a face at the window.
		{poseSeatedSleeping, poseSeatedBack},
		{poseSeatedSleepingAlt, poseSeatedBack},
	} {
		if got := deskView(c.base, art.North); got != c.want {
			t.Errorf("%s from behind is %s, want %s", c.base, got, c.want)
		}
		for _, f := range []art.Facing{art.South, art.East, art.West} {
			if got := deskView(c.base, f); got != c.base {
				t.Errorf("%s facing %d is %s: it stays itself when the sitter faces the camera", c.base, f, got)
			}
		}
	}
}

// The rest are the ports of S/character/colors.rs.

// labOf is c in OKLab, by Björn Ottosson's published matrices.
func labOf(c pix.RGB) [3]float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c.R), lin(c.G), lin(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return [3]float64{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func deltaE(a, b pix.RGB) float64 {
	x, y := labOf(a), labOf(b)
	return math.Hypot(x[0]-y[0], math.Hypot(x[1]-y[1], x[2]-y[2]))
}

// contrastOf is WCAG 2.1's contrast ratio of two colors.
func contrastOf(a, b pix.RGB) float64 {
	luminance := func(c pix.RGB) float64 {
		lin := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestNoCapInkComesNearerAHairThanTheMeasuredMinimum(t *testing.T) {
	// The closest any cap ink comes to any hair, in OKLab: measured off the inks
	// as picked, not a perceptual threshold. A ratchet: an ink edited nearer a
	// hair the cap sits on fails here first.
	const capHairMin = 0.159
	nearest := math.Inf(1)
	for _, ink := range officeLooks().CapInks {
		for _, hair := range officeLooks().Hairs {
			nearest = min(nearest, deltaE(ink, hair))
		}
	}
	if nearest < capHairMin || nearest > capHairMin+0.001 {
		t.Errorf("a cap ink %v from a hair", nearest)
	}
}

// A cap is a graphic ringed in the pack's [characters] outline, so each ink holds
// the non-text bar against that ring, itself and in the one shade a cap draws.
func TestEveryCapShadeReadsAsAGraphicAgainstItsRing(t *testing.T) {
	const (
		outlineKey   = 'κ'
		capShade     = -1
		graphicRatio = 3.0
	)
	ring, ok := bundled(t).Palette().Get(outlineKey)
	if !ok || !ring.Opaque {
		t.Fatalf("the outline is %v, %v", ring, ok)
	}
	for _, ink := range officeLooks().CapInks {
		for _, level := range []int{0, capShade} {
			if got := contrastOf(ink.Ramp(level), ring.C); got < graphicRatio {
				t.Errorf("%s at step %d: %.2f:1", hexOf(ink), level, got)
			}
		}
	}
}

func TestAgentOverridesAreDeterministicPerID(t *testing.T) {
	slot := makeSlot(idOf("/a.jsonl"), agent.IdleActivity())
	if a, b := OverridesOf(slot, officeLooks()), OverridesOf(slot, officeLooks()); a != b {
		t.Errorf("%v and %v", a, b)
	}
	if a, b := OverridesOf(slot, officeLooks()), OverridesOf(slot.Clone(), officeLooks()); a != b {
		t.Errorf("%v and its clone's %v", a, b)
	}
}

func TestAgentOverridesGlowTintShiftsSkinTowardGivenColor(t *testing.T) {
	slot := makeSlot(idOf("/a.jsonl"), agent.IdleActivity())
	unlit, share := OverridesOf(slot, officeLooks()), officeLooks().ScreenShare
	greenGlow, blueGlow := pix.RGB{R: 140, G: 240, B: 170}, pix.RGB{R: 100, G: 160, B: 255}
	green, blue := WorkTint(unlit.Skin, greenGlow, share), WorkTint(unlit.Skin, blueGlow, share)
	if green.G <= unlit.Skin.G {
		t.Errorf("green glow should push skin green (lit=%d, unlit=%d)", green.G, unlit.Skin.G)
	}
	if blue.B <= unlit.Skin.B {
		t.Errorf("blue glow should push skin blue (lit=%d, unlit=%d)", blue.B, unlit.Skin.B)
	}

	// Shirt, hair and pants are what they are unlit, wherever the art draws them.
	pack := bundled(t)
	c := officeCache(pack)
	standing := pack.Piece(art.Standing)
	dark := c.Frame(slot, Pose{Piece: art.Standing}).Cells()
	lit := c.Frame(slot, Pose{Piece: art.Standing, Glow: &greenGlow}).Cells()
	for _, key := range []rune{'B', 'H', 'P', 'S'} {
		marked := standing.Recolored(0, map[rune]art.Pixel{key: {C: pix.RGB{R: 1, G: 2, B: 3}, Opaque: true}}).Cells()
		for i, own := range standing.FrameAt(0).Cells() {
			if inKey := own != marked[i]; inKey && (dark[i] == lit[i]) != (key != 'S') {
				t.Errorf("the pixel %d, drawn in %q, is %v unlit and %v lit", i, key, dark[i], lit[i])
			}
		}
	}
}

// 18 in a hundred of the tool's hue over 82 of the skin's, each sRGB channel
// rounded half away from zero, by whole numbers.
func TestWorkTintIsTheScreensHueOverTheSkin(t *testing.T) {
	channel := func(skin, tool uint8) uint8 { return uint8((82*int(skin) + 18*int(tool) + 50) / 100) }
	for _, skin := range officeLooks().Skins {
		for _, th := range worldtest.Variants() {
			for _, kind := range []agent.ToolKind{agent.ToolEdit, agent.ToolBash, agent.ToolOther} {
				tool := th.ToolGlow.ForKind(kind)
				want := pix.RGB{R: channel(skin.R, tool.R), G: channel(skin.G, tool.G), B: channel(skin.B, tool.B)}
				if got := WorkTint(skin, tool, officeLooks().ScreenShare); got != want {
					t.Errorf("%s under %s is %s, want %s", hexOf(skin), hexOf(tool), hexOf(got), hexOf(want))
				}
			}
		}
	}
}

func glowsAs(t *testing.T, what string, s *agent.Slot, want *pix.RGB) {
	t.Helper()
	if got := WorkGlow(s, &worldtest.Variants()[0].ToolGlow); !agent.EqPtr(got, want) {
		t.Errorf("%s glows %v, want %v", what, got, want)
	}
}

func TestKindDerivationReproducesTheStringParseTintForRepresentativeDisplays(t *testing.T) {
	glow := &worldtest.Variants()[0].ToolGlow
	running := func(d *agent.ToolDetail) *agent.Slot {
		use := &agent.ToolUse{Kind: agent.ToolKindFromDetail(d)}
		if d != nil {
			use.Detail = new(d.Display())
		}
		return makeSlot(idOf("/g.jsonl"), agent.RunningActivity(use))
	}
	for _, c := range []struct {
		detail *agent.ToolDetail
		want   pix.RGB
	}{
		{agent.TaskDetail(), glow.Agent},
		{agent.GenericDetail("Edit src/main.rs"), glow.Edit},
		{agent.GenericDetail("Write: src/foo.rs"), glow.Edit},
		{agent.GenericDetail("MultiEdit lib.rs"), glow.Edit},
		{agent.GenericDetail("Read: README.md"), glow.Read},
		{agent.GenericDetail("Bash: cargo test"), glow.Bash},
		{agent.GenericDetail("Grep: TODO"), glow.Grep},
		{agent.GenericDetail("Glob **/*.rs"), glow.Grep},
		{agent.GenericDetail("WebFetch https://x"), glow.Default},
		{nil, glow.Default},
	} {
		glowsAs(t, fmt.Sprintf("%+v", c.detail), running(c.detail), &c.want)
	}
	// A generic tool that merely spells a delegation word is not kind Task:
	// impossible from the decoders, which type every dispatch as one upstream.
	glowsAs(t, "an impostor", running(agent.GenericDetail("Delegating imposter")), &glow.Default)
}

func TestWorkGlowTintIsNoneUnlessRunning(t *testing.T) {
	glow := &worldtest.Variants()[0].ToolGlow
	slot := func(a agent.Activity) *agent.Slot { return makeSlot(idOf("/g.jsonl"), a) }
	glowsAs(t, "an edit", slot(agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit})), &glow.Edit)
	glowsAs(t, "an open turn between items", slot(agent.RunningActivity(nil)), &glow.Default)
	glowsAs(t, "idle", slot(agent.IdleActivity()), nil)
	glowsAs(t, "waiting", slot(agent.RequiresActionActivity(nil)), nil)
}

func TestAgentOverridesOutfitIsKeyedByCwdBasenameNotID(t *testing.T) {
	a := OverridesOf(makeSlotCwd("/demo/api/aaaa.jsonl", "/demo/api", false), officeLooks())
	b := OverridesOf(makeSlotCwd("/other/api/bbbb.jsonl", "/other/api", false), officeLooks())
	if a.Shirt != b.Shirt {
		t.Error("same basename should share shirt")
	}
	if a.Pants != b.Pants {
		t.Error("same basename should share pants")
	}
	if a.Hair == b.Hair && a.Skin == b.Skin {
		t.Error("different agents with the same cwd basename must differ in hair or skin")
	}
}

func TestAgentOverridesUnknownCwdFallsBackToIDOutfit(t *testing.T) {
	unknown := OverridesOf(makeSlotCwd("/x/aaaa.jsonl", "/whatever", true), officeLooks())
	empty := OverridesOf(makeSlotCwd("/x/aaaa.jsonl", "", false), officeLooks())
	if outfitOf(unknown) != outfitOf(empty) {
		t.Errorf("unknown wears %s, empty %s", outfitOf(unknown), outfitOf(empty))
	}
	if other := OverridesOf(makeSlotCwd("/x/zzzz.jsonl", "", false), officeLooks()); other.Shirt == empty.Shirt {
		t.Error("cwd-less agents keep distinct per-id outfits")
	}
}

func TestAgentOverridesSameIDDifferentCwdBasenameChangesOutfit(t *testing.T) {
	a := OverridesOf(makeSlotCwd("/p/aaaa.jsonl", "/demo/api", false), officeLooks())
	b := OverridesOf(makeSlotCwd("/p/aaaa.jsonl", "/demo/infra", false), officeLooks())
	if a.Shirt == b.Shirt {
		t.Error("different cwd basenames should pick different outfits")
	}
	if a.Hair != b.Hair || a.Skin != b.Skin {
		t.Errorf("%v and %v differ past their outfits", a, b)
	}
}

// Pins pix.MaxRampLevel against the colors a recolor feeds a ramp: every agent
// color keeps a shade of its own at every level a pack may declare.
func TestEveryAgentColorKeepsADistinctShadeAtEveryRampLevel(t *testing.T) {
	colors := slices.Concat(officeLooks().Hairs, officeLooks().Skins)
	for _, o := range officeLooks().Outfits {
		colors = append(colors, o.Shirt, o.Pants)
	}
	for _, c := range colors {
		for n := -pix.MaxRampLevel; n < pix.MaxRampLevel; n++ {
			if c.Ramp(n) == c.Ramp(n+1) {
				t.Errorf("%s: steps %d and %d are one shade", hexOf(c), n, n+1)
			}
		}
	}
}

// A slot's own words never reach its look but by its directory's name.
func TestAnAgentsLookReadsNothingElseOfItsSlot(t *testing.T) {
	plain := makeSlotCwd("/a.jsonl", "/work/app", false)
	busy := plain.Clone()
	busy.Source, busy.Label = "opencode", agent.Renamed("top of the class")
	busy.State = agent.RunningActivity(&agent.ToolUse{Detail: new(strings.Repeat("x", 300)), Kind: agent.ToolBash})
	busy.Desk, busy.TokensUsed, busy.Model = &agent.FloorDesk{Floor: 3, Index: 7}, 1<<40, new("claude-top")
	busy.Effort = &agent.EffortObservation{Value: "max"}
	busy.ParentID = new(idOf("/lead.jsonl"))
	if OverridesOf(plain, officeLooks()) != OverridesOf(busy, officeLooks()) || OutfitSeed(plain) != OutfitSeed(busy) {
		t.Errorf("%v and %v", OverridesOf(plain, officeLooks()), OverridesOf(busy, officeLooks()))
	}
}

func TestReadingALookChangesNoSlot(t *testing.T) {
	for i, cwd := range []string{"/work/App", "", "/w/ΟΔΟΣ\x07"} {
		s := makeSlotCwd("/"+strconv.Itoa(i), cwd, false)
		before := s.Clone()
		_, _, _ = OverridesOf(s, officeLooks()), OutfitSeed(s), WorkGlow(s, &worldtest.Variants()[0].ToolGlow)
		if !s.Equal(before) {
			t.Errorf("%q: %+v, was %+v", cwd, s, before)
		}
	}
}
