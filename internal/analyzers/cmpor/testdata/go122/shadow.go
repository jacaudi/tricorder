package a

// A local cmp shadows the package the message names: still reported, as
// modernize does (D5).
func localCmp(name string) string {
	cmp := 1
	_ = cmp
	if name == "" { // want `^name is set to "x" when zero; use name = cmp\.Or\(name, "x"\) \(Go 1\.22\)$`
		name = "x"
	}
	return name
}
