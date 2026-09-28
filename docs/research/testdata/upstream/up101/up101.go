// Package up101 shows a naked bool argument.
package up101

// Print renders v.
func Print(v string, verbose bool) string {
	if verbose {
		return "v: " + v
	}
	return v
}

// Run calls Print.
func Run() string {
	return Print("x", true) // UP-101: naked bool argument
}
