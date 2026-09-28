// Package up082 shows a generic function with a single instantiation.
package up082

func last[T any](xs []T) (T, bool) { // UP-82: generic with only one instantiation
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	return xs[len(xs)-1], true
}

// LastName returns the last name in names.
func LastName(names []string) (string, bool) { return last(names) }
