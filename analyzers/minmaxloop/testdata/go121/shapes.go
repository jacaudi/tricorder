package a

// typeParam is not reported: the element type is a type parameter.
func typeParam[T int | string](s []T) T {
	m := s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

// opSeed is not reported: the seed adds to m instead of setting it.
func opSeed(s []int) int {
	m := 1
	m += s[0]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

// multiSeed is not reported: the seed sets two variables.
func multiSeed(s []int) (int, int) {
	m, n := s[0], 0
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m, n
}

// opBody is not reported: the body adds to m instead of setting it.
func opBody(s []int) int {
	m := s[0]
	for _, v := range s {
		m += max(m, v)
	}
	return m
}

// multiBody is not reported: the body sets two variables.
func multiBody(s []int) (int, int) {
	n := 0
	m := s[0]
	for _, v := range s {
		m, n = max(m, v), n+1
	}
	return m, n
}

// sameArgs is not reported: max does not take both m and v.
func sameArgs(s []int) int {
	m := s[0]
	for _, v := range s {
		m = max(v, v)
	}
	return m
}

// otherCall is not reported: the body calls a function that is neither max nor min.
func otherCall(s []int, pick func(int, int) int) int {
	m := s[0]
	for _, v := range s {
		m = pick(m, v)
	}
	return m
}

// notEqualOp is not reported: != keeps neither the largest nor the smallest.
func notEqualOp(s []int) int {
	m := s[0]
	for _, v := range s {
		if v != m {
			m = v
		}
	}
	return m
}

// blankValue is not reported: the loop has no value variable.
func blankValue(s []int) int {
	m := s[0]
	for range s {
		m++
	}
	return m
}

// keyOnly is not reported: the loop ranges over indexes only.
func keyOnly(s []int) int {
	m := s[0]
	for i := range s {
		if s[i] > m {
			m = s[i]
		}
	}
	return m
}

// emptyIf is not reported: the if body is empty.
func emptyIf(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
		}
	}
	return m
}

// emptyBody is not reported: the loop body is empty.
func emptyBody(s []int) int {
	m := s[0]
	for _, v := range s {
		_ = v
	}
	return m
}

// fieldSeed is not reported: m is a field, not a variable.
func fieldSeed(s []int, st *struct{ m int }) {
	st.m = s[0]
	for _, v := range s {
		if v > st.m {
			st.m = v
		}
	}
}

// fullSlice is not reported: s[1:len(s):len(s)] is a three-index slice.
func fullSlice(s []int) int {
	m := s[0]
	for _, v := range s[1:len(s):len(s)] {
		if v > m {
			m = v
		}
	}
	return m
}

// constZero is not reported: a named index is not 0 for good, and the
// rewrite would bake in its current value (D144).
func constZero(s []int) int {
	const first = 0
	m := s[first]
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

// otherTail is not reported: the loop scans the tail of another slice.
func otherTail(s, other []int) int {
	m := s[0]
	for _, v := range other[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

// callCond is not reported: the condition is a call, not a comparison.
func callCond(s []int, bigger func(a, b int) bool) int {
	m := s[0]
	for _, v := range s {
		if bigger(v, m) {
			m = v
		}
	}
	return m
}

// notAssign is not reported: the if body is not an assignment.
func notAssign(s []int) int {
	m := s[0]
	for _, v := range s {
		if v > m {
			println(v)
		}
	}
	return m
}

// otherTarget is not reported: max's result goes to another variable.
func otherTarget(s []int) (int, int) {
	x := 0
	m := s[0]
	for _, v := range s {
		x = max(m, v)
	}
	return m, x
}

// A parenthesised literal 0 is still the seed index.
func parenZero(s []int) int {
	m := s[(0)] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

const one = 1

// namedTail is not reported: s[one:] is not the literal s[1:] (D144).
func namedTail(s []int) int {
	m := s[0]
	for _, v := range s[one:] {
		if v > m {
			m = v
		}
	}
	return m
}

// seedInSlice is not reported: the seed changes m, which picks the slice the
// loop ranges over, so the loop scans a different slice than s[0] came from.
func seedInSlice(rows [][]int, m int) int {
	m = rows[m][0]
	for _, v := range rows[m] {
		if v > m {
			m = v
		}
	}
	return m
}

// seedInExpr is not reported: m is inside the index expression, not its last
// identifier, and the seed changes the slice the loop ranges over.
func seedInExpr(rows [][]int, m, off int) int {
	m = rows[m-off][0]
	for _, v := range rows[m-off] {
		if v > m {
			m = v
		}
	}
	return m
}

// seedInNested is not reported: m picks a row, and k follows it.
func seedInNested(grid [][][]int, m, k int) int {
	m = grid[m][k][0]
	for _, v := range grid[m][k] {
		if v > m {
			m = v
		}
	}
	return m
}

// deref's message parenthesizes *p before indexing it.
func deref(p *[]int) int {
	m := (*p)[0] // want `^loop scans \*p for its maximum; use slices\.Max\(\*p\), which panics on an empty slice as \(\*p\)\[0\] does \(Go 1\.21\)$`
	for _, v := range *p {
		if v > m {
			m = v
		}
	}
	return m
}
