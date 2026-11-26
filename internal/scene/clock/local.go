package clock

import "time"

// LocalHour is the fractional hour of day in t's own location, hour plus
// minute/60, in [0, 24). The location is t's: nothing here reads the system zone.
func LocalHour(t time.Time) float32 {
	return float32(t.Hour()) + float32(t.Minute())/60.0
}
