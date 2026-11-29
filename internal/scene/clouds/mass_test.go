package clouds

import (
	"testing"

	"tuios-agent-floor/internal/scene/rng"
)

// clouds.rs:295 cumulus: a heap's skirt is one lobe per SKIRT_PITCH of its
// width, at least SKIRT_LOBES_MIN, the last it draws, each sat SKIRT_SIT of its
// radius above the base; no lobe strays a width from its center.
func TestACumulusHasItsSkirt(t *testing.T) {
	const cx, base, width, height = 0, 10, 12, 6
	lobes := cumulus(rng.NewStream(1), cx, base, width, height)
	n := max(int(width/skirtPitch), skirtLobesMin)
	if n != 4 {
		t.Fatalf("max(int(12/3), 2) = %d, want 4", n)
	}
	if len(lobes) <= n {
		t.Fatalf("%d lobes, want more than the skirt's %d", len(lobes), n)
	}
	sat := 0
	for i, l := range lobes {
		if l.y == base-l.r*skirtSit {
			sat++
			if i < len(lobes)-n {
				t.Errorf("lobe %d %+v sits as a skirt lobe before the skirt", i, l)
			}
		}
		if west, east := l.x-l.r, l.x+l.r; west < cx-width || east > cx+width {
			t.Errorf("lobe %d %+v spans %v..%v, beyond %v..%v", i, l, west, east, cx-width, cx+width)
		}
	}
	if sat != n {
		t.Errorf("%d lobes sit at y = base - r*%v, want the skirt's %d", sat, skirtSit, n)
	}
	skirt := lobes[len(lobes)-n:]
	for i, l := range skirt {
		if l.y != base-l.r*skirtSit {
			t.Errorf("skirt lobe %d %+v: y = %v, want %v", i, l, l.y, base-l.r*skirtSit)
		}
		if l.r < width*skirtR[0] || l.r >= width*skirtR[1] {
			t.Errorf("skirt lobe %d %+v: r outside %v..%v", i, l, width*skirtR[0], width*skirtR[1])
		}
		if i > 0 && l.x <= skirt[i-1].x {
			t.Errorf("skirt lobe %d at %v, not east of %v", i, l.x, skirt[i-1].x)
		}
	}
}
