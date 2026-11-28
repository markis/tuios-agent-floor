package layout

// mask is the walkable mask of the floor b keeps pieces on: what blocks every
// floor (the insets, the north wall's band, the baseboard and the room walls),
// each desk, each piece's padded ground by its entry, and each blocked box. A
// piece on the wall stamps its ground under the wall's last row, and one on the
// band on the band's own rows, and only where its entry has a footprint, as any
// piece does.
func (b *floorBuild) mask(pieces []Placed) *Mask {
	mask := newFloorMask(b.pack.Room(), b.bufW, b.bufH, b.inner, b.topMargin, b.walls)
	stampDesks(b.pack, mask, b.desks)
	for _, p := range pieces {
		stampGround(mask, defOf(p.Piece), pivotOf(p.Piece), p.standsAt(b.pack.Room(), b.topMargin))
	}
	for _, box := range b.blocked {
		mask.MarkBlocked(box.X, box.Y, box.W, box.H, 0)
	}
	return mask.Freeze()
}
