package fixture

// Copy returns a copy of names; appendclone wants slices.Clone.
func Copy(names []string) []string {
	return append(names[:0:0], names...)
}
