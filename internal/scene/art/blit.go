package art

import "tuios-agent-floor/internal/scene/pix"

// Blit composites f into dst with its top-left at (x, y), skipping transparent
// pixels; dst's bounds and clip keep what lands.
func Blit(f *Frame, x, y int, dst *pix.Buffer) {
	w := f.W()
	for i, p := range f.Cells() {
		if p.Opaque {
			dst.Put(x+i%w, y+i/w, p.C)
		}
	}
}
