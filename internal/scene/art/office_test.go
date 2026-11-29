package art

import "tuios-agent-floor/assets"

// officeDir is the office theme's directory in assets.FS, which holds its pack.
const officeDir = "themes/office"

// loadOffice loads the office theme's pack, embedded in the binary, afresh.
func loadOffice() (*Pack, error) { return LoadPack(assets.FS, officeDir) }
