// Package up039 plants else blocks after terminating if blocks (UP-39).
package up039

import "strconv"

// Sign returns 1 for positive n and 0 otherwise.
func Sign(n int) int {
	if n > 0 {
		return 1
	} else { // UP-39: else after return
		n = 0
	}
	return n
}

// SumUntilNegative sums xs until the first negative value.
func SumUntilNegative(xs []int) int {
	total := 0
	for _, v := range xs {
		if v < 0 {
			break
		} else { // UP-39: else after break
			total += v
		}
	}
	return total
}

// SumPositive sums the positive values of xs.
func SumPositive(xs []int) int {
	total := 0
	for _, v := range xs {
		if v <= 0 {
			continue
		} else { // UP-39: else after continue
			total += v
		}
	}
	return total
}

// Clamp returns n, or 0 when n is negative.
func Clamp(n int) int {
	if n < 0 {
		n = 0
		goto done
	} else { // UP-39: else after goto
		n++
	}
done:
	return n
}

// Describe formats n, which must not be negative.
func Describe(n int) string {
	if n < 0 {
		panic("up039: negative input") //nolint:tricorder // libpanic: incidental, not UP-39 evidence
	} else { // UP-39: else after panic
		n *= 2
	}
	return strconv.Itoa(n)
}
