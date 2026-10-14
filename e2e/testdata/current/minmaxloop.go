package fixture

// Largest returns the largest of scores; minmaxloop wants slices.Max.
func Largest(scores []int) int {
	best := scores[0]
	for _, v := range scores[1:] {
		if v > best {
			best = v
		}
	}
	return best
}
