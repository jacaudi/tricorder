package a

// Test files are checked.
func label(name *string) string { // want `^name is a \*string read only as \*name`
	return "[" + *name + "]"
}
