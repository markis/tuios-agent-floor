package refimg

import (
	"errors"
	"image"
	"io/fs"
	"testing"

	"tuios-agent-floor/internal/scene/pix"
)

func TestLoadEmptyDaySize(t *testing.T) {
	b, err := Load(Path("empty-day.png"))
	if err != nil {
		t.Fatal(err)
	}
	if b.W() != 168 || b.H() != 116 {
		t.Fatalf("size %dx%d, want 168x116", b.W(), b.H())
	}
}

func TestCompareSelfIsFullShare(t *testing.T) {
	b, err := Load(Path("empty-day.png"))
	if err != nil {
		t.Fatal(err)
	}
	r := Compare(b, b.Clone(), nil, 0)
	if r.Share() != 1 || r.Compared != 168*116 || len(r.Worst) != 0 {
		t.Fatalf("got %+v share %v", r, r.Share())
	}
}

func TestCompareTolerance(t *testing.T) {
	want := pix.NewBuffer(4, 4, pix.RGB{R: 10, G: 10, B: 10})
	for _, tc := range []struct {
		delta  uint8
		within int
	}{{3, 16}, {4, 15}} {
		got := want.Clone()
		got.Put(2, 1, pix.RGB{R: 10, G: 10 + tc.delta, B: 10})
		r := Compare(got, want, nil, 3)
		if r.Within != tc.within || r.Compared != 16 {
			t.Errorf("delta %d: %+v", tc.delta, r)
		}
		if tc.delta == 4 && (len(r.Worst) != 1 || r.Worst[0] != (image.Point{X: 2, Y: 1})) {
			t.Errorf("worst %v", r.Worst)
		}
	}
}

func TestCompareMaskSkipsPixels(t *testing.T) {
	want := pix.NewBuffer(4, 4, pix.RGB{})
	got := want.Clone()
	got.Put(1, 1, pix.RGB{R: 200})
	r := Compare(got, want, []image.Rectangle{image.Rect(0, 0, 2, 2)}, 0)
	if r.Compared != 12 || r.Within != 12 {
		t.Fatalf("%+v", r)
	}
}

func TestCompareWorstOrderAndCap(t *testing.T) {
	want := pix.NewBuffer(10, 10, pix.RGB{})
	got := want.Clone()
	got.Put(5, 5, pix.RGB{R: 50})
	got.Put(1, 3, pix.RGB{G: 50})
	got.Put(7, 0, pix.RGB{B: 90})
	r := Compare(got, want, nil, 0)
	want3 := []image.Point{{7, 0}, {1, 3}, {5, 5}}
	if len(r.Worst) != 3 {
		t.Fatalf("%v", r.Worst)
	}
	for i, p := range want3 {
		if r.Worst[i] != p {
			t.Fatalf("worst %v, want %v", r.Worst, want3)
		}
	}
	all := pix.NewBuffer(10, 10, pix.RGB{R: 255})
	if n := len(Compare(all, want, nil, 0).Worst); n != 20 {
		t.Fatalf("worst len %d, want 20", n)
	}
}

func TestCompareSizeMismatch(t *testing.T) {
	r := Compare(pix.NewBuffer(3, 3, pix.RGB{}), pix.NewBuffer(4, 3, pix.RGB{}), nil, 0)
	if r.Share() != 0 {
		t.Fatalf("share %v", r.Share())
	}
}

func TestPathExists(t *testing.T) {
	for _, n := range []string{"empty-day", "empty-wide", "empty-night", "empty-dracula", "empty-minute", "empty-small", "empty-cyber"} {
		if _, err := Load(Path(n + ".png")); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
}

// go test runs in the directory of the package under test, whichever that is.
func TestPathIsFoundFromAnyPackage(t *testing.T) {
	for _, dir := range []string{".", "../scene", "../scene/layout", "testdata", "../.."} {
		t.Run(dir, func(t *testing.T) {
			t.Chdir(dir)
			if _, err := Load(Path("empty-day.png")); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestPathOutsideTheModuleIsJustNotThere(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := Load(Path("empty-day.png")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want %v", err, fs.ErrNotExist)
	}
}
