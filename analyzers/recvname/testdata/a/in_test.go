package a

// Test files are checked too.
func (b *Shape) InTest() {} // want `^receiver b does not abbreviate Shape; use a one or two letter abbreviation of the type`
