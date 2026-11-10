package a

import "strings"

func notFollowedByMinusOne(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return len(s)
}

func otherNotFound(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -2
}

func statementBetween(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	println("missing")
	return -1
}

func noReturnAfter(s []string, x string) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	panic("missing")
}

func twoResults(s []string, x string) (int, bool) {
	for i, v := range s {
		if v == x {
			return i, true
		}
	}
	return -1, false
}

func twoResultsErr(s []string, x string) (int, error) {
	for i, v := range s {
		if v == x {
			return i, nil
		}
	}
	return -1, errNotFound
}

func returnsElement(s []int, x int) int {
	for _, v := range s {
		if v == x {
			return v
		}
	}
	return -1
}

func returnsOffset(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i + 1
		}
	}
	return -1
}

func condUsesIndex(s []int, x int) int {
	for i, v := range s {
		if v == x && i > 0 {
			return i
		}
	}
	return -1
}

func condIgnoresElement(s []int, ok bool) int {
	for i := range s {
		if ok {
			return i
		}
	}
	return -1
}

func condUsesOtherSlice(s, other []int, x int) int {
	for i := range s {
		if other[i] == x {
			return i
		}
	}
	return -1
}

func needleUsesIndex(s []int) int {
	for i := range s {
		if s[i] == s[i+1] {
			return i
		}
	}
	return -1
}

func extraStatement(s []int, x int) int {
	n := 0
	for i, v := range s {
		if v == x {
			n++
			return i
		}
	}
	return -1
}

func extraStatementAfterIf(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
		x++
	}
	return -1
}

func withElse(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		} else {
			continue
		}
	}
	return -1
}

func withInit(s []int, x int) int {
	n := 0
	for i, v := range s {
		if n++; v == x {
			return i
		}
	}
	return -1
}

func notSlices(m map[string]int, str string, arr [3]int, p *[3]int, ch chan int, x int) int {
	for i, v := range arr {
		if v == x {
			return i
		}
	}
	return -1
}

// An array or a pointer to an array is not a slice: slices.Index takes a
// slice, so the array form is not reported (stmtident recognizes the loops
// for clearloop, which suggests clear(a[:])).
func overArrayIndex(arr [3]int, x int) int {
	for i := 0; i < len(arr); i++ {
		if arr[i] == x {
			return i
		}
	}
	return -1
}

func overArrayPointer(p *[3]int, x int) int {
	for i, v := range p {
		if v == x {
			return i
		}
	}
	return -1
}

func overArrayPointerIndex(p *[3]int, x int) int {
	for i := 0; i < len(p); i++ {
		if p[i] == x {
			return i
		}
	}
	return -1
}

func overString(str string, x rune) int {
	for i, c := range str {
		if c == x {
			return i
		}
	}
	return -1
}

func overMap(m map[int]int, x int) int {
	for i, v := range m {
		if v == x {
			return i
		}
	}
	return -1
}

func assignedIndex(s []int, x int) int {
	var i int
	var v int
	for i, v = range s {
		if v == x {
			return i
		}
	}
	return -1
}

func funcLitInCondition(s []int, x int) int {
	for i, v := range s {
		if func() bool { return v == x }() {
			return i
		}
	}
	return -1
}

func addressInCondition(s []int, keep func(*int) bool) int {
	for i, v := range s {
		if keep(&v) {
			return i
		}
	}
	return -1
}

func receiveInCondition(s []int, ch chan int) int {
	for i, v := range s {
		if v == <-ch {
			return i
		}
	}
	return -1
}

func labelled(s []int, x int) int {
outer:
	for i, v := range s {
		if v == x {
			return i
		}
	}
	_ = 0
	goto outer
}

func shadowedLoopVar(s []int, x int) int {
	for i, v := range s {
		i := i + 1
		if v == x {
			return i
		}
	}
	return -1
}

func containsForm(s []int, x int) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func blankKey(s []int, x int) int {
	for _, v := range s {
		if v == x {
			return 0
		}
	}
	return -1
}

func threeClauseOffset(s []int, x int) int {
	for i := 1; i < len(s); i++ {
		if s[i] == x {
			return i
		}
	}
	return -1
}

func threeClauseStride(s []int, x int) int {
	for i := 0; i < len(s); i += 2 {
		if s[i] == x {
			return i
		}
	}
	return -1
}

func threeClauseShorter(s []int, x int) int {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == x {
			return i
		}
	}
	return -1
}

// s[i].bump() takes the address of the element in the slice and mutates it;
// the predicate of slices.IndexFunc would mutate a copy.
func indexFormPointerMethod(cs []counter) int {
	for i := range cs {
		if cs[i].bump() {
			return i
		}
	}
	return -1
}

type group struct{ inner counter }

func indexFormNestedPointerMethod(gs []group) int {
	for i := range gs {
		if gs[i].inner.bump() {
			return i
		}
	}
	return -1
}

type grid struct{ cells [2]counter }

func indexFormArrayPointerMethod(gs []grid) int {
	for i := range gs {
		if gs[i].cells[0].bump() {
			return i
		}
	}
	return -1
}

// In the value form, a pointer method on s[i] still mutates the slice element.
func valueFormElementPointerMethod(cs []counter) int {
	for i, v := range cs {
		if v.n > 0 && cs[i].bump() {
			return i
		}
	}
	return -1
}

func bareReturnInLoop(s []int, x int) (idx int) {
	for i := range s {
		if s[i] == x {
			return
		}
	}
	return -1
}

func bareReturnAfterLoop(s []int, x int) (idx int) {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return
}

func unreachableAfterReturn(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
			x++
		}
	}
	return -1
}

func parenthesisedPointerMethod(cs []counter) int {
	for i := range cs {
		if (cs[i]).bump() {
			return i
		}
	}
	return -1
}

// A forbidden node before a call in the condition still rejects the loop.

func check(int) bool { return true }

func keepCounter(*counter) bool { return true }

func indexBeforeCall(s []int) int {
	for i, v := range s {
		if i > 0 && check(v) {
			return i
		}
	}
	return -1
}

func addressBeforeCall(s []counter) int {
	for i := range s {
		if keepCounter(&s[i]) && check(s[i].n) {
			return i
		}
	}
	return -1
}

func pointerMethodBeforeCall(s []counter) int {
	for i := range s {
		if s[i].bump() && check(s[i].n) {
			return i
		}
	}
	return -1
}

func funcLitBeforeCall(s []int) int {
	for i, v := range s {
		if func() bool { return true }() && check(v) {
			return i
		}
	}
	return -1
}

// A named not-found constant is not -1 for good: the rewrite would bake in
// its current value (D144).
func namedNotFound(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return notFound
}

const one = 1

func plusOne(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return +1
}

func minusNamedOne(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -one
}

// A rejected construct followed by a call or unary operator still rejects
// the loop.

func later() bool { return true }

func eqLater(a, b int, _ bool) bool { return a == b }

func keepLater(*int, bool) bool { return true }

func fill([]byte) bool { return true }

func indexBeforeTrailingCall(s, want []int) int {
	for i, v := range s {
		if eqLater(v, want[i], later()) {
			return i
		}
	}
	return -1
}

func addressWithTrailingCall(s []int) int {
	for i := range s {
		if s[i] > 0 && keepLater(&s[i], later()) {
			return i
		}
	}
	return -1
}

func pointerMethodThenOr(cs []counter) int {
	for i := range cs {
		if cs[i].n > 0 && cs[i].bump() || later() {
			return i
		}
	}
	return -1
}

func capturingFuncLitThenCall(s []int) int {
	for i, v := range s {
		if func() bool { return i > v }() && later() {
			return i
		}
	}
	return -1
}

func receiveThenNot(s []int, ch chan int, b bool) int {
	for i, v := range s {
		if v == <-ch || !b {
			return i
		}
	}
	return -1
}

// Slicing an array element takes its address: fill mutates the slice
// element in the loop and a copy in the predicate.

type block struct{ data [4]byte }

func slicedArrayElement(s [][4]byte) int {
	for i := range s {
		if fill(s[i][:]) {
			return i
		}
	}
	return -1
}

func slicedArrayField(s []block) int {
	for i := range s {
		if fill(s[i].data[:]) {
			return i
		}
	}
	return -1
}

// The assignment-and-break form is not matched (design §5.2 Ignores).
func breakForm(s []int, x int) int {
	idx := -1
	for i, v := range s {
		if v == x {
			idx = i
			break
		}
	}
	return idx
}

func pairLater(int, []byte) bool { return true }

func indexBeforeSlice(s [][4]byte) int {
	for i, v := range s {
		if pairLater(i, v[:]) {
			return i
		}
	}
	return -1
}

// A type-parameter element may be an array: slicing it takes its address.
func typeParamArray[A ~[4]byte](s []A) int {
	for i := range s {
		if fill(s[i][:]) {
			return i
		}
	}
	return -1
}

// A pointer receiver spelled through an alias still takes the element's
// address.
type tally struct{ n int }

type tallyPtr = *tally

func (t tallyPtr) bump() bool { t.n++; return t.n > 2 }

func aliasReceiver(s []tally) int {
	for i := range s {
		if s[i].bump() {
			return i
		}
	}
	return -1
}

// Reading s[i] after a call that may write the backing array through another
// path: the loop re-reads the element, the IndexFunc predicate holds a copy
// taken before the call.

func reset(s []int) bool { s[0] = 7; return true }

func readAfterCall(s []int) int {
	for i := range s {
		if reset(s) && s[i] == 7 {
			return i
		}
	}
	return -1
}

func readAfterAliasedPointerMethod(cs, others []counter) int {
	for i := range cs {
		if others[0].bump() && cs[i].n > 1 {
			return i
		}
	}
	return -1
}

func readAfterCallValueForm(s []int) int {
	for i, v := range s {
		if v > 0 && reset(s) && s[i] == 7 {
			return i
		}
	}
	return -1
}

// The condition is inside the loop's scope, so the i in ss[i] is the loop's
// own: every pass searches a different row.
func sliceNamesIndex(ss [][]int, x int) int {
	for i := 0; i < len(ss[i]); i++ {
		if ss[i][i] == x {
			return i
		}
	}
	return -1
}

// The spec leaves s[i] and a call in one expression unordered (gc hoists the
// call), so the loop and the IndexFunc predicate may read different elements
// when the call writes the backing array through another path. Only a call
// that has the read among its arguments, or one sequenced after the read by
// && or ||, is safe.

func pick() string { return "" }

func mutate() int { return 0 }

func indexUnorderedWithCall(s []int) int {
	for i := range s {
		if s[i] == mutate() {
			return i
		}
	}
	return -1
}

func indexUnorderedInArguments(s []string) int {
	for i := range s {
		if strings.HasPrefix(s[i], pick()) {
			return i
		}
	}
	return -1
}

func readRightOfOr(s []int) int {
	for i := range s {
		if ready() || s[i] > 0 {
			return i
		}
	}
	return -1
}
