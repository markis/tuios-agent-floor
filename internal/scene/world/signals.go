package world

// Signals is which of the office's live signals a theme shows ([signals] in
// theme.toml, every key required): each is gated at the one place that makes
// it.
type Signals struct {
	MonitorGlow bool // a running agent's monitor glows in its tool's color
	IdleDim     bool // a standby screen dims, and a vacant floor's lamps
	Halo        bool // a lit monitor throws a halo
	FaceTint    bool // a lit screen tints its user's face
	TokenTower  bool // a desk's paper tower grows with its agent's tokens
	NeonAlert   bool // the neon turns to its alert color while someone waits
	NeonDim     bool // the neon dims while the room is calm or vacant
}
