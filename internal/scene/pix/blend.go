package pix

import "math"

// Blend is tint over base at coverage a, per sRGB channel as the web
// composites: each result rounds half away from zero and saturates.
func Blend(base, tint RGB, a float32) RGB {
	return RGB{blend(base.R, tint.R, a), blend(base.G, tint.G, a), blend(base.B, tint.B, a)}
}

func blend(a, b uint8, t float32) uint8 {
	v := float32(a)*(1.0-t) + float32(b)*t
	switch {
	case v != v: // NaN: Rust's `as u8` gives 0
		return 0
	case v <= 0:
		return 0
	case v >= 255:
		return 255
	}
	return uint8(math.Round(float64(v)))
}
