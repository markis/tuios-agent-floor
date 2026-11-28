package art

// PackLoads is how many times LoadPack has run in this process.
func PackLoads() int64 { return packLoads.Load() }
