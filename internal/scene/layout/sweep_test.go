package layout

import "testing"

// stride is a wide sweep's step: full, or coarse under -short and under the race
// detector, which slows a layout many times over and looks for races, not for
// odd sizes. A coarse step is a multiple of the full one, so a coarse sweep
// visits a subset of the full one's offices. It still meets every seed, every
// listed overlap and every tall aisle's height, and lays out offices side by
// side; the sizes in between are left to the plain run.
func stride(full, coarse int) int {
	if raceBuild || testing.Short() {
		return coarse
	}
	return full
}
