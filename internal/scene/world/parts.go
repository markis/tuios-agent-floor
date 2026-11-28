package world

import (
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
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
// A field is named after the code constant it stands for, less the part's
// own word ("neonTubeWhiten" is Neon.TubeWhiten), and its comment names the
// constant. Values are read-only once loaded.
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
// dark, the rest the base (paint.carpet.at). The hash is
// (x*Mix[0] + y*Mix[1]) ^ (x*Mix[2]) ^ (y*Mix[3]), in uint32.
type Speckle struct {
	Period     int    `range:"1,1024"`  // paint.specklePeriod
	Mix        [4]int `range:"0,65535"` // the hash's multipliers, paint/background.go:59
	LightCodes []int  // the codes that take the light tone, paint/background.go:61
	DarkCodes  []int  // the codes that take the dark tone, paint/background.go:63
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
// a transom across it (layout.WindowFrame).
type Frame struct {
	TransomPct int `range:"0,100"` // layout.transomPct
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

// CitySky is today's view: a dithered sky with its stars, sun and moon, a
// city in three planes, and the clouds, each moving with the hour. Its
// fields are the fixed colors and constants of the outside, sky, skyline
// and clouds packages; the sky's own clock (when the sun rises, the moon's
// month) stays in sky. Its sky's keys sit beside its city's in theme.toml.
type CitySky struct {
	Sky

	// The city (skyline).
	CityDepths    [3]CityDepth // skyline.depths, far, mid and near
	LitDayPct     int          `range:"0,100"` // skyline.litDayPct
	LitDayGlow    float32      // skyline.litDayGlow
	DarkGlassTone float32      // skyline.darkGlassTone
	BlinkOffIn    int          `range:"1,1024"` // skyline.blinkOffIn
	BeaconRed     pix.RGB      // skyline.beaconRed
	BeaconIn      int          `range:"1,1024"` // skyline.beaconIn
	BlockW        [2]int       `range:"1,64"`   // skyline.blockW
	BlockHPct     [2]int       `range:"0,100"`  // skyline.blockHPct
	WestJitter    int          `range:"1,64"`   // skyline.westJitter

	// How far each of a building's materials sits from its facade
	// (skyline.colorsOf).
	MaterialStops MaterialStops

	// The clouds (clouds/light.go, clouds/layer.go): each light's lit, body and
	// shade tones, and the city's glow on a night's shade.
	CloudDay     [3]pix.RGB // clouds.day.tones
	CloudSunset  [3]pix.RGB // clouds.sunset.tones
	CloudNight   [3]pix.RGB // clouds.night.tones
	CityGlow     pix.RGB    // clouds.cityGlow
	CityGlowStep float32    // clouds.cityGlowStep
	GlowNight    float32    // clouds.glowNight
	GlowGrain    float32    `range:"0.01,1024"` // clouds.glowGrain
	GlowShare    float32    // clouds.glowShare
	CloudSkyMix  [3]float32 // how far a far, mid and near cloud leans to the sky behind it, clouds.depth.skyMix
}

// Sky is today's sky with no city before it and no clouds in it: the
// dithered sky, its stars, its sun and its moon, moving with the hour, and
// what it casts on the room. It is a city-sky's values less the city's and
// the clouds'.
type Sky struct {
	// The sky (outside/sky.go, sky/tones.go).
	SkyBands           int        `range:"2,16"` // outside.skyBands
	BlazeMin           float32    // outside.blazeMin
	BlazeShare         float32    // outside.blazeShare
	Blaze              pix.RGB    // outside.blaze
	BlazeLean          [3]float32 // outside.blazeLean
	SunTint            pix.RGB    // sky.sunTint
	HorizonAt          float32    `range:"0.01,1"` // sky.horizonAt, above 0: the glass's rows are divided by it
	NightGroundDim     float32    // sky.nightGroundDim
	DaylightGroundLift float32    // sky.daylightGroundLift
	ObjectWashShare    float32    // sky.objectWashShare
	StarMin            float32    `range:"0,0.99"` // sky.starMin, below 1: the stars ramp in over the rest
	GroundTintShare    float32    // sky.GroundTintShare
	TwilightShare      float32    // how far a warm body pulls the glass toward twilight, sky/tones.go:94-95
	GroundTints        GroundTints

	// The stars (outside/stars.go).
	StarColor          pix.RGB // outside.starColor
	StarAlphaMax       float32 // outside.starAlphaMax
	StarSparsity       int     `range:"1,1024"` // outside.starSparsity
	StarCycleBaseBeats int     `range:"1,1024"` // outside.starCycleBaseBeats, at least 1: a twinkle's cycle divides its beat
	StarCycleSpanBeats int     `range:"1,1024"` // outside.starCycleSpanBeats
	StarTwinkleShown   int     // the phases in StarTwinklePhases a star shines, outside/stars.go:52
	StarTwinklePhases  int     `range:"1,1024"` // outside/stars.go:52

	// The sun and the moon (outside/disc.go).
	DiscRadius  float32 `range:"0,64"`    // outside.discRadius
	GlowRadius  float32 `range:"0.01,64"` // outside.glowRadius
	GlowAlpha   float32 // outside.glowAlpha
	HorizonFrac float32 // outside.horizonFrac
	ArcRiseFrac float32 // outside.arcRiseFrac
	MinDiscVis  float32 // outside.minDiscVis
	HorizonFade float32 `range:"0.001,1"` // outside.horizonFade
	MoonShadow  pix.RGB // outside.moonShadow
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

// GroundTints is the cast each weather lends the ground (sky.weatherGroundTint).
type GroundTints struct {
	Clear, Rain, Storm, Snow, Fog, Overcast, Windy, Smog pix.RGB
}

// MaterialStops is how many ramp stops each of a building's materials sits
// from the hour's building tone, below 0 darker (skyline.colorsOf). The
// facade is the tone itself; the glass and the sign are colors of their own.
type MaterialStops struct {
	Shade   int `range:"-16,16"`
	Roof    int `range:"-16,16"`
	Mullion int `range:"-16,16"`
	Detail  int `range:"-16,16"`
}

// CityDepth is how one plane of the city looks and stands (skyline.depth).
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
	TubeWhiten       float32    // paint.neonTubeWhiten
	InteriorTint     float32    // paint.neonInteriorTint
	White            pix.RGB    // paint.white, the lit tube's anchor
	Black            pix.RGB    // paint.black, the unlit tube's anchor
	HaloRadius       int        `range:"0,64"` // light.NeonHaloRadius
	HaloBrand        float32    // light.neonHaloBrand
	HaloAlert        float32    // light.neonHaloAlert
	BreathMS         int        `range:"1,600000"` // light.neonBreathMS
	BreathFloor      float32    // light.neonBreathFloor
	AlertBreathMS    int        `range:"1,600000"` // light.neonAlertBreathMS
	AlertBreathFloor float32    // light.neonAlertBreathFloor
	DaylightMin      float32    // light.neonDaylightMin
	Alert            NeonLevels // light.NeonAlert
	Running          NeonLevels // light.NeonRunning
	Calm             NeonLevels // light.NeonCalm
	Vacant           NeonLevels // light.NeonVacant
	Flash            NeonLevels // light.NeonFlash
	FadeMS           int        `range:"1,600000"` // room.fadeMS
	StutterMS        int        `range:"1,600000"` // room.stutterMS
	StutterFlashesMS [][2]int   `range:"0,600000"` // room.stutterFlashesMS, [start, end) in a stutter
}

// NeonLevels is how alarmed and how lit the sign is (light.NeonLevels).
type NeonLevels struct {
	Alert float32
	Power float32
}

// check refuses a starved tube at full power, which the halo divides by its
// lack, and a flash outside its stutter.
func (n *Neon) check() *invalid {
	if n.Vacant.Power >= 1 {
		return invalidf("vacant", "has power %v: a starved tube must have less than 1", n.Vacant.Power)
	}
	for i, f := range n.StutterFlashesMS {
		if f[0] >= f[1] || f[1] > n.StutterMS {
			return invalidf("stutter_flashes_ms", "[%d] is %v, not a window within a stutter of %d ms", i, f, n.StutterMS)
		}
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
	Rows []string // paint.clockDial
	Hands
}

// Hands are a clock's two hands, from its face's middle point to the nearest
// of eight directions: how far each reaches past the middle. Their keys sit
// beside their clock's in theme.toml.
type Hands struct {
	HourReach           int `range:"0,16"` // the hour hand's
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
type Falloff struct {
	FloorLampRadius      int         `range:"1,64"` // light.FloorLampRadius
	DeskLampRadius       int         `range:"1,64"` // light.DeskLampRadius
	FloorLampGain        float32     // light.floorLampGain
	DeskLampMax          float32     // light.deskLampMax
	ScreenIdleMax        float32     // light.ScreenIdleMax
	MonitorHaloIntensity float32     // light.monitorHaloIntensity
	MonitorHaloW         int         `range:"1,64"` // light.monitorHaloW
	MonitorHaloH         int         `range:"1,64"` // light.monitorHaloH
	MonitorHaloShare     float32     // light.monitorHaloShare
	SpillSill            float32     // light.spillSill
	SpillDepth           int         `range:"1,256"` // light.SpillDepth
	SpillMaxWiden        int         `range:"0,64"`  // light.spillMaxWiden
	SpillSlantMax        float32     // sky.spillSlantMax
	Bayer                [4][4]uint8 `range:"0,15"`   // light.bayer4x4
	FalloffTones         int         `range:"1,16"`   // light.FalloffTones
	Seam                 float32     `range:"0.01,1"` // light.Seam
	NoonShadow           float32     // light.noonShadow
	NightShadowLoss      float32     // light.nightShadowLoss
	ContactReach         int         `range:"0,64"` // light.contactReach
	ContactFlatten       int         `range:"1,64"` // light.contactFlatten
	ContactHalfHMin      int         `range:"0,64"` // light.contactHalfHMin
	ContactHalfHMax      int         `range:"0,64"` // light.contactHalfHMax
	VacancyMinLevel      float32     // room.minLevel
	VacancyDebounceMS    int         `range:"0,600000"` // room.debounce
	VacancyEaseTauMS     float32     `range:"1,600000"` // room.easeTauMS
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
	MullionStride int      `range:"1,1024"` // paint.mullionStride
	GlintAt       int      `range:"0,64"`   // paint.glintAt
	GlintGap      int      `range:"0,64"`   // paint.glintGap
	PaneLift      int      `range:"0,16"`   // paint.paneLift
	RimLift       [3]uint8 // paint.rimLift
	PostLift      [3]uint8 // paint.postLift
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
	BinOuter            pix.RGB // paint.binOuter
	BinRim              pix.RGB // paint.binRim
	BagLiner            pix.RGB // paint.bagLiner
	BagFill             pix.RGB // paint.bagFill
	MeetingFabric       pix.RGB // paint.meetingFabric
	MeetingFabricLit    pix.RGB // paint.meetingFabricLit
	CoolerWater         pix.RGB // art.CoolerWater
	RunnerLatticeStride int     `range:"1,1024"` // paint.runnerLatticeStride

	DeskBulbKey   rune          // art.DeskBulbKey
	ClockFaceKey  rune          // art.ClockFaceKey
	CupKey        rune          // art.cupKey
	CupShadeKey   rune          // art.cupShadeKey
	PaperKey      rune          // art.paperKey
	PaperShadeKey rune          // art.paperShadeKey
	ApplianceKeys ApplianceKeys // art.ApplianceOverrides

	ScreenCasingTint float32 // paint.screenCasingTint
	ScreenUpperLift  float32 // paint.screenUpperLift
	ScanlineLift     float32 // paint.scanlineLift
	SteamCycleMS     int     `range:"1,600000"` // paint.steamCycleMS
	SteamPuffs       int     `range:"1,64"`     // paint.steamPuffs
	SteamRowMS       int     `range:"1,600000"` // paint.steamRowMS
	SteamWiggleMS    int     `range:"1,600000"` // paint.steamWiggleMS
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
