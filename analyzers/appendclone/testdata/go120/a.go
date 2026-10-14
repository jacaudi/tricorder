package a

func belowGate(s []int) ([]int, []int) {
	return append(s[:0:0], s...), append([]int(nil), s...)
}
