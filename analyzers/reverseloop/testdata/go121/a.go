package a

type Stack struct{ items []string }

type Names []string

func twoIndexes(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // want `^loop reverses s one swap at a time; use slices\.Reverse\(s\) \(Go 1\.21\)$`
		s[i], s[j] = s[j], s[i]
	}
}

func twoIndexesOtherOrder(s []int) {
	for i, j := 0, len(s)-1; j > i; i, j = i+1, j-1 { // want `use slices\.Reverse\(s\)`
		s[j], s[i] = s[i], s[j]
	}
}

func otherNames(b []byte) {
	for lo, hi := 0, len(b)-1; lo < hi; lo, hi = lo+1, hi-1 { // want `use slices\.Reverse\(b\)`
		b[lo], b[hi] = b[hi], b[lo]
	}
}

func parenthesized(s []int) {
	for i, j := 0, len((s))-1; (i) < (j); i, j = (i)+1, (j)-1 { // want `^loop reverses s one swap at a time; use slices\.Reverse\(s\) \(Go 1\.21\)$`
		(s)[i], (s[j]) = s[(j)], (s[i])
	}
}

func halfLength(s []int) {
	for i := 0; i < len(s)/2; i++ { // want `^loop reverses s one swap at a time; use slices\.Reverse\(s\) \(Go 1\.21\)$`
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func halfLengthOtherSpelling(s []int) {
	for i := 0; i < len(s)/2; i++ { // want `use slices\.Reverse\(s\)`
		s[len(s)-i-1], s[i] = s[i], s[len(s)-i-1]
	}
}

func fields(st *Stack, n Names) {
	for i, j := 0, len(st.items)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(st\.items\)`
		st.items[i], st.items[j] = st.items[j], st.items[i]
	}
	for i := 0; i < len(n)/2; i++ { // want `use slices\.Reverse\(n\)`
		n[i], n[len(n)-1-i] = n[len(n)-1-i], n[i]
	}
}

func elementTypes(fs []float64, ps []*Stack, ss [][]int) {
	for i, j := 0, len(fs)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(fs\)`
		fs[i], fs[j] = fs[j], fs[i]
	}
	for i, j := 0, len(ps)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(ps\)`
		ps[i], ps[j] = ps[j], ps[i]
	}
	for i, j := 0, len(ss)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(ss\)`
		ss[i], ss[j] = ss[j], ss[i]
	}
}

func fromString(str string) string {
	r := []rune(str)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(r\)`
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
