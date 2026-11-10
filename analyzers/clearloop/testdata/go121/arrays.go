package a

type Frame struct {
	hdr  [4]byte
	rows *[3]int
}

type Block [8]uint64

// An array is zeroed through its slice: clear(a[:]). All three loop
// spellings of an array, a field of one and a pointer to one are reported.
func arrayPositives(arr [4]int, p *[4]int, f *Frame, pf *Frame, blk *Block, words [2][3]int) {
	for i := range arr { // want `^loop zeroes every element of arr one at a time; use clear\(arr\[:\]\) \(Go 1\.21\)$`
		arr[i] = 0
	}
	for i := 0; i < len(arr); i++ { // want `use clear\(arr\[:\]\)`
		arr[i] = 0
	}
	for i := range p { // want `^loop zeroes every element of p one at a time; use clear\(p\[:\]\) \(Go 1\.21\)$`
		p[i] = 0
	}
	for i := 0; i < len(p); i++ { // want `use clear\(p\[:\]\)`
		p[i] = 0
	}
	for i := range f.hdr { // want `^loop zeroes every element of f\.hdr one at a time; use clear\(f\.hdr\[:\]\) \(Go 1\.21\)$`
		f.hdr[i] = 0
	}
	for i := 0; i < len(pf.hdr); i++ { // want `use clear\(pf\.hdr\[:\]\)`
		pf.hdr[i] = 0
	}
	for i := range f.rows { // want `use clear\(f\.rows\[:\]\)`
		f.rows[i] = 0
	}
	for i := range blk { // want `use clear\(blk\[:\]\)`
		blk[i] = 0
	}
	for i := range words { // want `use clear\(words\[:\]\)`
		words[i] = [3]int{}
	}
	for i, _ := range arr { // want `use clear\(arr\[:\]\)`
		arr[i] = 0
	}
}

func arrayNotZero(arr [4]int, p *[4]int, f *Frame, other [4]int, x int) {
	for i := range arr { // not zero
		arr[i] = 1
	}
	for i := range p {
		p[i] = x
	}
	for i := 0; i < len(p); i++ {
		p[i] = i
	}
	for i := range f.hdr { // a different array
		other[i] = 0
	}
	for i := range arr { // more than the assignment
		arr[i] = 0
		x++
	}
	for i := range arr[:2] { // range expression differs from the indexed one
		arr[i] = 0
	}
	for i := 1; i < len(arr); i++ { // does not start at 0
		arr[i] = 0
	}
	for i := 0; i < len(p)-1; i++ { // stops early
		p[i] = 0
	}
}

func shadowedClearArray(arr [4]int) {
	clear := 1
	_ = clear
	for i := range arr { // clear is not the builtin here
		arr[i] = 0
	}
}

func arrayEffects() {
	for i := range newPointer() { // the range expression has an effect
		newPointer()[i] = 0
	}
}

func newPointer() *[4]int { return new([4]int) }

// A dereferenced or operand is parenthesised before [:].
func arrayOperands(p *[4]int, pp **[4]int) {
	for i := range *p { // want `^loop zeroes every element of \*p one at a time; use clear\(\(\*p\)\[:\]\) \(Go 1\.21\)$`
		(*p)[i] = 0
	}
	for i := range **pp { // want `use clear\(\(\*\*pp\)\[:\]\)`
		(**pp)[i] = 0
	}
}

type Empty [0]int

// A zero-length array is not reported: the loop runs zero times, while
// clear(p[:]) on a nil *[0]T panics (D135). One element is.
func arrayZeroLength(a [0]int, p *[0]int, e Empty, pe *Empty, one [1]int) {
	for i := range a {
		a[i] = 0
	}
	for i := 0; i < len(p); i++ {
		p[i] = 0
	}
	for i := range e {
		e[i] = 0
	}
	for i := range pe {
		pe[i] = 0
	}
	for i := range one { // want `use clear\(one\[:\]\)`
		one[i] = 0
	}
}
