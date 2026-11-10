package a

func extraStatement(s []int) int {
	n := 0
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
		n++
	}
	return n
}

func logsEachSwap(s []int) {
	for i := 0; i < len(s)/2; i++ {
		println(i)
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

// i <= j also reverses (the middle element swaps with itself); the canonical
// loop is i < j.
func inclusive(s []int) {
	for i, j := 0, len(s)-1; i <= j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func wrongStart(s []int) {
	for i, j := 1, len(s)-1; i < j; i, j = i+1, j-1 { // leaves s[0] in place
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s); i < j; i, j = i+1, j-1 { // j starts out of range
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-2; i < j; i, j = i+1, j-1 { // leaves the last element in place
		s[i], s[j] = s[j], s[i]
	}
}

func wrongStep(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+2, j-2 { // swaps every other pair
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-2 {
		s[i], s[j] = s[j], s[i]
	}
}

// A full-length bound swaps every pair twice, which is the identity.
func fullLength(s []int) {
	for i := 0; i < len(s); i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

// An even-length slice keeps its middle pair in place.
func shortHalf(s []int) {
	for i := 0; i < (len(s)-1)/2; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func notASwap(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[i], s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[i] = s[j], s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j+0], s[i+1]
	}
}

func twoSlices(s, t []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], t[j] = t[j], s[i]
	}
	for i, j := 0, len(t)-1; i < j; i, j = i+1, j-1 { // bound of another slice
		s[i], s[j] = s[j], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(t)-1-i] = s[len(t)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(t)-i-1] = s[len(t)-i-1], s[i]
	}
}

func notSlices(arr [4]int, p *[4]int, m map[int]int, str string) {
	for i, j := 0, len(arr)-1; i < j; i, j = i+1, j-1 { // slices.Reverse takes a slice
		arr[i], arr[j] = arr[j], arr[i]
	}
	for i := 0; i < len(p)/2; i++ {
		p[i], p[len(p)-1-i] = p[len(p)-1-i], p[i]
	}
}

func impureSlice(get func() []int) {
	for i, j := 0, len(get())-1; i < j; i, j = i+1, j-1 {
		get()[i], get()[j] = get()[j], get()[i]
	}
}

func assignedVars(s []int) {
	var i, j int
	for i, j = 0, len(s)-1; i < j; i, j = i+1, j-1 { // the indexes outlive the loop
		s[i], s[j] = s[j], s[i]
	}
	_, _ = i, j
}

func differentBound(s []int, n int) {
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 { // n may not be len(s)
		s[i], s[j] = s[j], s[i]
	}
	for i := 0; i < n/2; i++ {
		s[i], s[n-1-i] = s[n-1-i], s[i]
	}
}

func shadowedLen(s []int) {
	len := func([]int) int { return 4 }
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func conditionOnOtherIndex(s []int) {
	for i, j := 0, len(s)-1; i < len(s); i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func backwards(s []int) {
	for i, j := len(s)-1, 0; i > j; i, j = i-1, j+1 { // not a spelling design §5.4 lists
		s[i], s[j] = s[j], s[i]
	}
}

func wrongMirror(s []int) {
	for i := 0; i < len(s)/2; i++ { // one short of the far end
		s[i], s[len(s)-2-i] = s[len(s)-2-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-i-2] = s[len(s)-i-2], s[i]
	}
	for i := 0; i < len(s)/2; i++ { // one past the far end
		s[i], s[len(s)-i] = s[len(s)-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ { // neighbours, not ends
		s[i], s[i+1] = s[i+1], s[i]
	}
}

func pair(s []int) (int, int) { return 0, len(s) - 1 }

func next(i, j int) (int, int) { return i + 1, j - 1 }

func pairShapes(s []int, k int) {
	for i, j := pair(s); i < j; i, j = i+1, j-1 { // indexes from a call
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)+1; i < j; i, j = i+1, j-1 { // len(s)+1, not len(s)-1
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; k < j; i, j = i+1, j-1 { // condition on another variable
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; j >= i; i, j = i+1, j-1 { // j >= i is i <= j
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; k > i; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; j > k; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i = i + 1 { // j never moves
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = next(i, j) { // steps from a call
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; k, j = i+1, j-1 { // i never moves
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, k = i+1, j-1 { // j never moves
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+2, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i-1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j+1 {
		s[i], s[j] = s[j], s[i]
	}
	for i, j := 0, len(s)-1; i < j; i, j = k+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func swapShapes(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // a copy, not a swap
		s[i] = s[j]
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[i], s[i]
	}
}

func halfShapes(s []int, k int) {
	for i, _ := 0, 0; i < len(s)/2; i++ { // two loop variables
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 1; i < len(s)/2; i++ { // leaves s[0] in place
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i <= len(s)/2; i++ { // swaps the middle pair back on odd lengths
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; k < len(s)/2; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; i-- {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; k++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)-2; i++ { // len(s)-2, not len(s)/2
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	for i := 0; i < len(s)/2; i++ { // len(s)-1+i is past the end
		s[i], s[len(s)-1+i] = s[len(s)-1+i], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)+i-1] = s[len(s)+i-1], s[i]
	}
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-k-1] = s[len(s)-k-1], s[i]
	}
}

// The bound is inside the loop's scope, so the i in ss[i] is the loop's own:
// every pass reverses a different row.
func sliceNamesIndex(ss [][]int) {
	for i := 0; i < len(ss[i])/2; i++ {
		ss[i][i], ss[i][len(ss[i])-1-i] = ss[i][len(ss[i])-1-i], ss[i][i]
	}
}
