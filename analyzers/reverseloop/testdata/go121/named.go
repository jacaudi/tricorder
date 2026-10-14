package a

// Named constants are not the literals the loop shapes need (D144).
const (
	zero = 0
	one  = 1
	two  = 2
)

func namedPairStart(s []int) {
	for i, j := zero, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func namedPairEnd(s []int) {
	for i, j := 0, len(s)-one; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func namedStep(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+one, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func namedHalfStart(s []int) {
	for i := zero; i < len(s)/2; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func namedHalf(s []int) {
	for i := 0; i < len(s)/two; i++ {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func namedMirror(s []int) {
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-i-one] = s[len(s)-i-one], s[i]
	}
}

func namedMirrorFirst(s []int) {
	for i := 0; i < len(s)/2; i++ {
		s[i], s[len(s)-one-i] = s[len(s)-one-i], s[i]
	}
}
