// Package worldtest is the office theme for the tests of what draws from a
// theme: loaded once in a process, as the program loads it once.
package worldtest

import (
	"fmt"
	"sync"

	"tuios-office/internal/scene/world"
)

// office is the office theme, loaded the first time it is asked for.
var office = sync.OnceValues(func() (*world.World, error) { return world.Load("office") })

// Office is the office theme, the same one each call: every caller shares it,
// so none may change it (a test that needs another copies it). It panics where
// the embedded theme does not load, which its own tests report first
// (internal/scene/world).
func Office() *world.World {
	w, err := office()
	if err != nil {
		panic(fmt.Sprintf("worldtest: the office theme does not load: %v", err))
	}
	return w
}
