package pix

import "testing"

func TestBlendIsEachChannelOverTheBaseByCoverage(t *testing.T) {
	base, tint := RGB{0, 100, 255}, RGB{255, 0, 0}
	cases := []struct {
		a    float32
		want RGB
	}{
		{0, base},
		{1, tint},
		{0.5, RGB{128, 50, 128}}, // 127.5 rounds away from zero
		{0.25, RGB{64, 75, 191}},
	}
	for _, c := range cases {
		if got := Blend(base, tint, c.a); got != c.want {
			t.Errorf("Blend(a=%v) = %v, want %v", c.a, got, c.want)
		}
	}
}

func TestBlendSaturates(t *testing.T) {
	if got := Blend(RGB{200, 200, 200}, RGB{255, 255, 255}, 3); got != (RGB{255, 255, 255}) {
		t.Errorf("over-coverage = %v", got)
	}
	if got := Blend(RGB{200, 200, 200}, RGB{0, 0, 0}, 3); got != (RGB{}) {
		t.Errorf("negative = %v", got)
	}
}
