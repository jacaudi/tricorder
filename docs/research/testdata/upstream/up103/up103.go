// Package up103 shows deep nesting.
package up103

// Deep classifies its inputs.
func Deep(a, b, c, d, e int) string {
	if a > 0 {
		if b > 0 {
			if c > 0 {
				if d > 0 {
					if e > 0 {
						for range a {
							if a > b { // UP-103: nesting depth 7
								return "deep"
							}
						}
					}
				}
			}
		}
	}
	return "shallow"
}
