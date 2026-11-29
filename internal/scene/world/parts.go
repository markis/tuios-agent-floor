package world

import (
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
)

// Parts is what the painters draw the room from, one field per part. Each
// part is a Kind and one pointer per kind it may take, the pointer tagged
// with its kind's name: Load sets Kind and the one pointer it names, and
// leaves the others nil. A later kind is one more pointer and its struct.
//
// In theme.toml a part is a table under [parts], its kind's name at kind and
// its kind's values beside it, each the snake_case of its field; the fields
// of a struct a kind embeds are its own (CitySky's Sky, Dial's Hands). A theme
// that sets a part sets all of it: kind and values come from one theme,
// never part from its base.
//
// Each field's comment says what its value is. Values are read-only once
// loaded.
type Parts struct {
	Floor     Floor
	Wall      Wall
	Window    Window
	View      View
	Sign      Sign
	Door      Door
	Clock     Clock
	Light     Light
	Glass     Glass
	Furniture Furniture
}

// Floor is the ground below the wall's band.
type Floor struct {
	Kind    string
	Speckle *Speckle `kind:"speckle"`
	Tiles   *Tiles   `kind:"tiles"`
}

// Tiles is a surface laid from the pack's art, repeated: the floor's from its
// top-left both ways, cast by the weather's ground tint as the speckle is
// (Sky.GroundTintShare); the wall's along its band from the band's foot, the
// tile's last row on the band's last and, above its top, its rows from the
// first through the one its repeat_y mark names (else all of them) again and
// again, its posts and trim the tile's own. Its colors are the art's, so the
// hour's ground wash falls on it, as on the carpet.
type Tiles struct {
	Sprite string // the pack's piece or [sprites] art, its first frame with no transparent cell
}

// Speckle is a carpet whose tone at each pixel is a hash of x and y modulo
// Period: the codes in LightCodes take the light tone, those in DarkCodes the
// dark, the rest the base. The hash is (x*Mix[0] + y*Mix[1]) ^ (x*Mix[2]) ^
// (y*Mix[3]), in uint32.
type Speckle struct {
	Period     int    `range:"1,1024"`  // the speckle's cycle: the hash modulo it picks the tone
	Mix        [4]int `range:"0,65535"` // the hash's multipliers
	LightCodes []int  // the codes that take the light tone
	DarkCodes  []int  // the codes that take the dark tone
}

// check refuses a code the period never reaches.
func (s *Speckle) check() *invalid {
	for _, c := range [...]struct {
		key   string
		codes []int
	}{{"light_codes", s.LightCodes}, {"dark_codes", s.DarkCodes}} {
		for _, code := range c.codes {
			if code >= s.Period {
				return invalidf(c.key, "holds %d, which a period of %d never reaches", code, s.Period)
			}
		}
	}
	return nil
}

// Wall is the north wall's band, its posts and its trim.
type Wall struct {
	Kind  string
	Band  *Band  `kind:"band"`
	Tiles *Tiles `kind:"tiles"`
}

// Band is the wall as one flat band over the windows' rows, posts between its
// windows and a trim row at its foot, all from the room's geometry and the
// variant's colors.
type Band struct{}

// Window is a window in the wall.
type Window struct {
	Kind   string
	Frame  *Frame        `kind:"frame"`
	Sprite *SpriteWindow `kind:"sprite"`
}

// Frame is a window framed on every side, with a mullion down its middle and
// a transom across it (layout.WindowFrame draws it).
type Frame struct {
	TransomPct int `range:"0,100"` // where the transom crosses the window, in percent of its height from the top
}

// SpriteWindow is a window framed by the pack's art, no wider than the
// room's narrowest window, over each window's whole box: stretched to it by
// repeating a column and a row, those its stretch_x and stretch_y marks name,
// else its middle ones, and fit to a shorter window by dropping rows from that
// row down. A transparent cell between the first and the last opaque cell of
// its row is glass, and shows the view; one outside them shows the wall. The
// frame takes the hour's ground wash, as the wall it is set in.
type SpriteWindow struct {
	Sprite string // the pack's piece or [sprites] art
}

// View is what the windows look out on.
type View struct {
	Kind    string
	CitySky *CitySky `kind:"city-sky"`
	Sky     *Sky     `kind:"sky"`
}

// TheSky is the sky of v, whichever kind it is: a city-sky's own, or a sky.
func (v *View) TheSky() *Sky {
	if v.CitySky != nil {
		return &v.CitySky.Sky
	}
	return v.Sky
}

// CitySky is today's view: a sky with a city in three planes before it. Its
// fields are the colors and measures the outside and skyline packages draw it
// with; the sky's own clock (when the sun rises, the moon's month) stays in
// sky. Its sky's keys sit beside its city's in theme.toml.
type CitySky struct {
	Sky

	// The city.
	CityDepths    [3]CityDepth // how each plane of it looks and stands: far, mid and near
	LitDayPct     int          `range:"0,100"` // the percent of its windows lit at noon
	LitDayGlow    float32      // how strongly a lit window glows at noon, where daylight washes it out
	DarkGlassTone float32      // how far a dark window sits from the variant's dark glass toward its building's tone
	BlinkOffIn    int          `range:"1,1024"` // one lit window in this many stays dark
	BeaconRed     pix.RGB      // an aviation obstruction light's red
	BeaconIn      int          `range:"1,1024"` // one of the tallest near towers in this many carries a beacon
	BlockW        [2]int       `range:"1,64"`   // a plain block's least and most width
	BlockHPct     [2]int       `range:"0,100"`  // a plain block's least and most height, in percent of its band
	// WestJitter is one more than the most columns west of the run a plane's
	// first building may start, so that the planes' edges do not line up.
	WestJitter int `range:"1,64"`

	// How far each of a building's materials sits from its facade.
	MaterialStops MaterialStops
}

// Sky is today's sky: the dithered sky, its stars, its sun and its moon,
// moving with the hour, the clouds that cross it, and what it casts on the
// room. It is a city-sky's values less the city's.
type Sky struct {
	// The sky. SkyBands is the flat bands the glass's sky steps through,
	// zenith first: at most the 16 the sky holds a tone for (outside's
	// maxSkyBands), and its dither never reaches past the last while
	// Falloff.Seam is at most half a tone.
	SkyBands   int        `range:"2,16"`
	BlazeMin   float32    // the golden hour below which its blaze is too faint to paint
	BlazeShare float32    // how far a full golden hour pulls open sky toward Blaze
	Blaze      pix.RGB    // the golden hour's color
	BlazeLean  [3]float32 // how far red, green and blue each lean toward Blaze: red most, so the cast reads orange
	SunTint    pix.RGB    // pale, warm midday sunlight
	// HorizonAt is how far down the glass, as a share of it, the sky reaches
	// its horizon color from its zenith's; above 0, for the glass's rows are
	// divided by it.
	HorizonAt          float32 `range:"0.01,1"`
	NightGroundDim     float32 // how far a fully dark hour dims the room
	DaylightGroundLift float32 // how far a fully lit hour lifts the room
	ObjectWashShare    float32 // a sprite's share of the room's wash: less than the ground's, for its art has contrast to keep
	// StarMin is the strength below which the stars are too faint to show;
	// below 1, for above it they ramp in from nothing.
	StarMin         float32 `range:"0,0.99"`
	GroundTintShare float32 // how far the weather's cast pulls the ground toward its color
	TwilightShare   float32 // how far a warm body pulls the glass toward twilight
	GroundTints     GroundTints

	// The stars.
	StarColor          pix.RGB // a star's color
	StarAlphaMax       float32 // how far a star at full strength blends toward StarColor
	StarSparsity       int     `range:"1,1024"` // one cell in this many holds a star
	StarCycleBaseBeats int     `range:"1,1024"` // the shortest twinkle cycle, in beats; at least 1, for a cycle divides its beat
	StarCycleSpanBeats int     `range:"1,1024"` // how many cycle lengths there are, from the shortest up a beat at a time
	StarTwinkleShown   int     // how many of a twinkle's phases a star shines
	StarTwinklePhases  int     `range:"1,1024"` // the phases of a twinkle cycle

	// The sun and the moon.
	DiscRadius  float32 `range:"0,64"`    // the sun's and the moon's radius, in cells
	GlowRadius  float32 `range:"0.01,64"` // how far a disc's halo reaches past its limb
	GlowAlpha   float32 // the halo's strongest blend toward the disc's core
	HorizonFrac float32 // where the horizon sits down the wall's band, as a share of it
	ArcRiseFrac float32 // how much of the band a disc's arc climbs
	MinDiscVis  float32 // the visibility below which no disc is drawn
	HorizonFade float32 `range:"0.001,1"` // the altitude over which a rising disc fades in
	MoonShadow  pix.RGB // the moon's unlit side

	// The clouds: each light's lit, body and shade tones, and the city's glow
	// on a night's shade, for a view whose city glows. A sky with no city
	// shows the same clouds and sets GlowShare to 0: there is no city to
	// light them.
	CloudDay     [3]pix.RGB // a cloud's lit, body and shade tones by day
	CloudSunset  [3]pix.RGB // a cloud's lit, body and shade tones at sunset
	CloudNight   [3]pix.RGB // a cloud's lit, body and shade tones at night
	CityGlow     pix.RGB    // the city's warm light on a night's shade
	CityGlowStep float32    // how far a glowing shade is taken toward CityGlow
	GlowNight    float32    // how far into the night a shade must be to glow
	GlowGrain    float32    `range:"0.01,1024"` // how many cells across a patch of the glow is
	GlowShare    float32    // the noise a patch must pass to glow: the higher, the fewer patches glow
	CloudSkyMix  [3]float32 // how far a far, mid and near cloud leans to the sky behind it
}

// check refuses a twinkle that shines more phases than it has.
func (v *Sky) check() *invalid {
	if v.StarTwinkleShown > v.StarTwinklePhases {
		return invalidf("star_twinkle_shown", "is %d of only %d phases", v.StarTwinkleShown, v.StarTwinklePhases)
	}
	return nil
}

// check refuses what its sky refuses, and a span whose least is past its
// most.
func (v *CitySky) check() *invalid {
	if bad := v.Sky.check(); bad != nil {
		return bad
	}
	switch {
	case v.BlockW[0] > v.BlockW[1]:
		return invalidf("block_w", "is least %d, past its most %d", v.BlockW[0], v.BlockW[1])
	case v.BlockHPct[0] > v.BlockHPct[1]:
		return invalidf("block_h_pct", "is least %d, past its most %d", v.BlockHPct[0], v.BlockHPct[1])
	}
	for i, d := range v.CityDepths {
		if d.Gap[0] > d.Gap[1] {
			return invalidf("city_depths", "[%d].gap is least %d, past its most %d", i, d.Gap[0], d.Gap[1])
		}
	}
	return nil
}

// GroundTints is the cast each weather lends the ground.
type GroundTints struct {
	Clear, Rain, Storm, Snow, Fog, Overcast, Windy, Smog pix.RGB
}

// MaterialStops is how many ramp stops each of a building's materials sits
// from the hour's building tone, below 0 darker. The facade is the tone
// itself; the glass and the sign are colors of their own.
type MaterialStops struct {
	Shade   int `range:"-16,16"`
	Roof    int `range:"-16,16"`
	Mullion int `range:"-16,16"`
	Detail  int `range:"-16,16"`
}

// CityDepth is how one plane of the city looks and stands.
type CityDepth struct {
	Salt        int     `range:"0,4294967295"` // tells the plane's hashes from the others'
	Lift        int     `range:"0,16"`         // ramp stops over the hour's building tone
	Haze        float32 // how far it fades toward the horizon
	LitNightPct int     `range:"0,100"` // windows lit at full dark
	BandPct     int     `range:"0,100"` // the most of the glass its buildings rise
	AltitudePct int     `range:"0,100"` // the share of that band a view from the top floor loses
	Gap         [2]int  `range:"0,64"`  // the least and the most columns after each building
}

// Sign is the sign on the wall.
type Sign struct {
	Kind   string
	Neon   *Neon       `kind:"neon"`
	Sprite *SpriteSign `kind:"sprite"`
}

// SpriteSign is a sign drawn from the pack's art, the room's neon panel's
// size, with the board's brand written on it in the variant's color Ink, and
// in AlertInk while someone on its floor waits on their user, where the theme
// shows NeonAlert. It has no tube, no halo and no dimming: it lights nothing,
// and takes the hour's wash as the furniture does. Each ink is a variant's
// color as its file spells it, its table and its key ("ui.neon_brand").
type SpriteSign struct {
	Sprite   string // the pack's piece or [sprites] art
	Ink      string
	AlertInk string
}

// check refuses an ink that is no color of a variant.
func (s *SpriteSign) check() *invalid {
	return inksOf(map[string]string{"ink": s.Ink, "alert_ink": s.AlertInk})
}

// inksOf refuses the first key, in key order, of inks whose ink is no color
// of a variant (theme.IsColor).
func inksOf(inks map[string]string) *invalid {
	for _, key := range sortedKeys(inks) {
		if !theme.IsColor(inks[key]) {
			return invalidf(key, "is %q, no color of a variant (a table and its key, as \"ui.neon_brand\")", inks[key])
		}
	}
	return nil
}

// Neon is today's sign: a tube driven by the room's mood, a faintly tinted
// interior, and a breathing halo (paint/background.go, light/neon.go,
// room/neon.go).
type Neon struct {
	TubeWhiten       float32 // how far a lit tube's hue is pushed toward White: a neon's core reads near-white
	InteriorTint     float32 // how much of the hue the dark interior takes at full power
	White            pix.RGB // the lit tube's anchor
	Black            pix.RGB // the unlit tube's anchor
	HaloRadius       int     `range:"0,64"` // how far the halo reaches past the sign's panel
	HaloBrand        float32 // the halo's strength in the brand hue
	HaloAlert        float32 // the halo's strength in the alert hue
	BreathMS         int     `range:"1,600000"` // the brand breath's period: slow, and a third of a second at the least (check)
	BreathFloor      float32 // the brand breath's trough, as a share of its crest
	AlertBreathMS    int     `range:"1,600000"` // the alert breath's period: faster, urgency without a strobe (check)
	AlertBreathFloor float32 // the alert breath's trough: deeper
	DaylightMin      float32 // the share of its halo daylight leaves the sign at noon; at night it keeps all of it

	// The sign's moods, which the room picks its light among.
	Alert   NeonLevels // someone is waiting on the user
	Running NeonLevels // agents are working, and nobody is waiting
	Calm    NeonLevels // everyone present is idle
	Vacant  NeonLevels // the room is vacant: the tube barely holds, and stutters
	Flash   NeonLevels // a stutter's flash: the starved tube catching for an instant

	FadeMS    int `range:"1,600000"` // how long the sign takes into a new mood
	StutterMS int `range:"1,600000"` // a starved tube's stutter cycle
	// StutterFlashesMS is the flashes in a stutter, each [start, end) ms
	// into it, in order. Each flash and each dark between, the cycle's wrap
	// too, lasts the photosensitive least (clock.PhotosensitivePhaseMinMS),
	// and no second of a stutter holds more flashes than
	// clock.PhotosensitiveFlashesPerSecond. None is a starved tube that
	// never catches.
	StutterFlashesMS [][2]int `len:"0,64" range:"0,600000"`
}

// NeonLevels is how alarmed and how lit the sign is: Alert is 0 for its brand
// hue and 1 for its alert hue, and Power is how hard its tube is driven, 0 to
// 1.
type NeonLevels struct {
	Alert float32
	Power float32
}

// check refuses a starved tube at full power, which the halo divides by its
// lack, a breath or a stutter that swings faster than the photosensitive
// allow, and a flash outside its stutter.
func (n *Neon) check() *invalid {
	if n.Vacant.Power >= 1 {
		return invalidf("vacant", "has power %v: a starved tube must have less than 1", n.Vacant.Power)
	}
	// A breath swings the halo from its floor to its crest and back once a
	// period: no more often than the stutter flashes.
	const secondMS, most = 1000, clock.PhotosensitiveFlashesPerSecond
	for _, b := range [...]struct {
		key string
		ms  int
	}{{"breath_ms", n.BreathMS}, {"alert_breath_ms", n.AlertBreathMS}} {
		if b.ms*most < secondMS {
			return invalidf(b.key, "is %d ms: a breath lasts at least %d ms, %d a second at most, for the photosensitive",
				b.ms, (secondMS+most-1)/most, most)
		}
	}
	for i, f := range n.StutterFlashesMS {
		if f[0] >= f[1] || f[1] > n.StutterMS {
			return invalidf("stutter_flashes_ms", "[%d] is %v, not a window within a stutter of %d ms", i, f, n.StutterMS)
		}
	}
	return n.checkStutter()
}

// checkStutter refuses a flash, or the dark after it up to the next (the
// cycle's first, past its end), shorter than clock.PhotosensitivePhaseMinMS;
// flashes out of order; and more than clock.PhotosensitiveFlashesPerSecond
// flashes in any second of the stutter, played round, in loop time. Each
// flash is a window within the stutter (check).
func (n *Neon) checkStutter() *invalid {
	const key, least, most = "stutter_flashes_ms", clock.PhotosensitivePhaseMinMS, clock.PhotosensitiveFlashesPerSecond
	flashes := n.StutterFlashesMS
	for i, f := range flashes {
		if f[1]-f[0] < least {
			return invalidf(key, "[%d] is %v, a flash of %d ms: one lasts at least %d ms, for the photosensitive", i, f, f[1]-f[0], least)
		}
		if i > 0 && f[0] < flashes[i-1][1] {
			return invalidf(key, "[%d] is %v, which does not start after the flash before it ends, for the photosensitive", i, f)
		}
		next := flashes[0][0] + n.StutterMS
		if i+1 < len(flashes) {
			next = flashes[i+1][0]
		}
		if dark := next - f[1]; dark >= 0 && dark < least {
			return invalidf(key, "[%d] is %v, dark %d ms after it: a dark lasts at least %d ms, for the photosensitive", i, f, dark, least)
		}
	}
	// The stutter played round often enough that every second, those across
	// a wrap too, lies in it: a flash and its dark take 2*least of it at the
	// least, so a second holds a few.
	const secondMS = 1000
	rounds := secondMS/n.StutterMS + 2
	ms := func(v int) uint64 { return uint64(max(v, 0)) }
	samples := make([]clock.Sample, 0, 1+2*rounds*len(flashes))
	samples = append(samples, clock.Sample{})
	for r := range rounds {
		for _, f := range flashes {
			start, end := ms(r*n.StutterMS+f[0]), ms(r*n.StutterMS+f[1])
			samples = append(samples, clock.Sample{MS: start, Level: 1}, clock.Sample{MS: end})
		}
	}
	if got := clock.MostFlashesInASecond(samples); got > most {
		return invalidf(key, "flashes %d times in a second: at most %d, for the photosensitive", got, most)
	}
	return nil
}

// Door is the door the agents come in by.
type Door struct {
	Kind     string
	Elevator *Elevator `kind:"elevator"`
}

// Elevator is a door drawn from a sprite whose frames are shut, opening and
// open, at the frame its walkers have it at.
type Elevator struct {
	Sprite string // the pack's piece or [sprites] art
}

// Clock is the clock on the wall.
type Clock struct {
	Kind        string
	Dial        *Dial        `kind:"dial"`
	SpriteHands *SpriteHands `kind:"sprite-hands"`
}

// Dial is a code-drawn clock face: Rows draws it, R its rim and F its face in
// the variant's clock colors, and its Hands in the variant's clock hand
// (paint.paintClock).
type Dial struct {
	Rows []string // the dial, row by row: R its rim, F its face, . nothing
	Hands
}

// Hands are a clock's two hands, from its face's middle point to the nearest
// of eight directions: how far each reaches past the middle. Their keys sit
// beside their clock's in theme.toml.
type Hands struct {
	HourReach           int `range:"0,16"` // the hour hand's length past the middle
	MinuteReach         int `range:"0,16"` // the minute hand's at a cardinal
	DiagonalMinuteReach int `range:"0,16"` // the minute hand's at a diagonal
}

// SpriteHands is a clock face drawn from the pack's art, the room's clock's
// size, with today's Hands over it in the variant's color Hand, spelled as a
// SpriteSign's ink is. It lights nothing, and takes the hour's wash as the
// furniture does.
type SpriteHands struct {
	Sprite string // the pack's piece or [sprites] art
	Hand   string
	Hands
}

// check refuses a hand that is no color of a variant.
func (h *SpriteHands) check() *invalid { return inksOf(map[string]string{"hand": h.Hand}) }

// check refuses a dial that is not a rectangle of rim, face and nothing.
func (d *Dial) check() *invalid {
	for i, r := range d.Rows {
		if len(r) != len(d.Rows[0]) {
			return invalidf("rows", "[%d] is %d wide, the first %d", i, len(r), len(d.Rows[0]))
		}
		for _, c := range r {
			if c != '.' && c != 'R' && c != 'F' {
				return invalidf("rows", "[%d] holds %q: a dial is drawn in R, F and .", i, c)
			}
		}
	}
	return nil
}

// Light is the lamps, halos, spill and shadows.
type Light struct {
	Kind    string
	Falloff *Falloff `kind:"falloff"`
}

// Falloff is today's light: each emitter's level falls off in a few flat
// tones with ordered-dither seams, and solids pool shadows at their feet
// (light, room/vacancy.go).
//
// Its Seam is half a tone at most, for light.Nearest rounds a level to the
// nearer tone by it: a wider seam dithers a level at a tone's middle into the
// tone past it, which at the sky's horizon is a band the sky holds no tone
// for.
type Falloff struct {
	FloorLampRadius      int         `range:"1,64"` // the floor lamp's halo: a corner fixture's, much wider than a desk lamp's pool
	DeskLampRadius       int         `range:"1,64"` // a desk lamp's pool: narrower than a desk, so it leaves the next desk dark
	FloorLampGain        float32     // the floor lamp's level at full dark, before the room's own
	DeskLampMax          float32     // a desk lamp's pool at full dark, as a share of the lamp's own level
	ScreenIdleMax        float32     // the most a standby screen glows
	MonitorHaloIntensity float32     // a monitor halo's level
	MonitorHaloW         int         `range:"1,64"` // a monitor halo's width
	MonitorHaloH         int         `range:"1,64"` // a monitor halo's height
	MonitorHaloShare     float32     // the share of its level a monitor halo's center gets
	SpillSill            float32     // the sun's spill at the sill, as a share of the sunlight
	SpillDepth           int         `range:"1,256"` // how far below its window the spill reaches, in rows
	SpillMaxWiden        int         `range:"0,64"`  // the most the spill widens past its window on either side
	SpillSlantMax        float32     // the steepest the spill leans, at the low-sun extremes
	Bayer                [4][4]uint8 `range:"0,15"`     // the ordered dither's threshold matrix
	FalloffTones         int         `range:"1,16"`     // how many flat tones a falloff steps through from its peak down
	Seam                 float32     `range:"0.01,0.5"` // the share of each tone, at its top, that dithers into the next: half at most
	NoonShadow           float32     // a shadow's strength at noon, where it is crispest
	NightShadowLoss      float32     // how much of NoonShadow the night takes away: the lamps' shadows are softer
	ContactReach         int         `range:"0,64"` // how far a contact shadow reaches past each side of its solid
	ContactFlatten       int         `range:"1,64"` // how much flatter than wide a contact shadow lies on the floor
	ContactHalfHMin      int         `range:"0,64"` // the least a contact shadow reaches either side of its base, in rows
	ContactHalfHMax      int         `range:"0,64"` // the most a contact shadow reaches either side of its base, in rows
	VacancyMinLevel      float32     // the light a vacant floor dims to, never black
	VacancyDebounceMS    int         `range:"0,600000"` // how long a vacant floor holds its light before it fades
	VacancyEaseTauMS     float32     `range:"1,600000"` // the time constant of the light's ease toward its level
}

// check refuses a contact shadow whose least depth is past its most.
func (f *Falloff) check() *invalid {
	if f.ContactHalfHMin > f.ContactHalfHMax {
		return invalidf("contact_half_h_min", "is %d, past contact_half_h_max %d", f.ContactHalfHMin, f.ContactHalfHMax)
	}
	return nil
}

// Glass is the room walls' glass.
type Glass struct {
	Kind       string
	SeeThrough *SeeThrough `kind:"see-through"`
}

// SeeThrough is today's glass: a pane steps what lies behind it up its own
// ramp, posts stand about every MullionStride, and a face-on pane catches a
// glint (paint/drawable.go).
type SeeThrough struct {
	MullionStride int      `range:"1,1024"` // about how far apart a run's posts stand
	GlintAt       int      `range:"0,64"`   // how far into a pane, along plus across, its glint's first stroke runs
	GlintGap      int      `range:"0,64"`   // how far beyond the first the glint's second stroke runs
	PaneLift      int      `range:"0,16"`   // the ramp stops a pane lifts what is behind it, the haze that makes it glass
	RimLift       [3]uint8 // how far the variant's trim is lifted, channel by channel, for a pane's rim
	PostLift      [3]uint8 // how far the variant's trim is lifted, channel by channel, for a run's posts and sill
}

// Furniture is what the furniture and the desk props take from the theme
// beside their art.
type Furniture struct {
	Kind     string
	Recolour *RecolourFurniture `kind:"recolour"`
}

// RecolourFurniture is today's furniture: the pack's art recolored by key
// from the variant, the code-drawn pieces' fixed colors, and what a desk
// shows: its cup's steam and its lit screen.
type RecolourFurniture struct {
	BinOuter            pix.RGB // a bin's outer wall
	BinRim              pix.RGB // a bin's rim
	BagLiner            pix.RGB // a bin bag's liner
	BagFill             pix.RGB // a bin bag's fill
	MeetingFabric       pix.RGB // the meeting sofa's fabric
	MeetingFabricLit    pix.RGB // the meeting sofa's fabric where the light catches it
	CoolerWater         pix.RGB // the water in the cooler's bottle
	RunnerLatticeStride int     `range:"1,1024"` // how far apart a runner's diamonds are

	// DeskBulbKey and ClockFaceKey are the keys a desk lamp's bulb, which
	// glows at any hour, and the wall clock's face are drawn in. Nothing reads
	// them yet: the pack is parsed before the parts, so it finds both by
	// art.DeskBulbKey and art.ClockFaceKey, which these hold.
	DeskBulbKey   rune
	ClockFaceKey  rune
	CupKey        rune          // the key a desk cup's body is drawn in
	CupShadeKey   rune          // the key a desk cup's shadow is drawn in
	PaperKey      rune          // the key the token tower and its sheet draw their paper in
	PaperShadeKey rune          // the key the token tower and its sheet draw their paper's shade in
	ApplianceKeys ApplianceKeys // the keys the appliances' art is drawn in

	ScreenCasingTint float32 // how far a lit screen's casing takes its glow's hue
	ScreenUpperLift  float32 // how far a lit screen's upper row of glass is lifted toward white
	ScanlineLift     float32 // how far a lit screen's scanline is lifted toward white
	SteamCycleMS     int     `range:"1,600000"` // one puff's rise, from the cup to gone
	SteamPuffs       int     `range:"1,64"`     // the puffs in flight at once, spaced evenly through the cycle
	SteamRowMS       int     `range:"1,600000"` // how long a puff holds each row of its rise
	SteamWiggleMS    int     `range:"1,600000"` // how long a puff holds each side of its wiggle
}

// ApplianceKeys is the pack key each appliance color of a variant recolors,
// named after theme.ApplianceColors' fields.
type ApplianceKeys struct {
	VendingBody   rune
	VendingPanel  rune
	VendingDrinks [4]rune
	VendingTrim   rune
	VendingDark   rune
	PrinterBody   rune
	PrinterTop    rune
	PrinterGlass  rune
	PrinterPaper  rune
	PrinterTray   rune
}
