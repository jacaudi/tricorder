package a

// A local cmp takes the name the suggestion would write.
func localCmp(name string) string {
	cmp := 1
	_ = cmp
	if name == "" {
		name = "x"
	}
	return name
}
