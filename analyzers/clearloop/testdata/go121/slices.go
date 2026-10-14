package a

type pair struct{ a, b int }

type grid [3]int

type Level int

const LevelUnknown Level = 0

type Dur int64

func zero() int { return 0 }

func slicePositives(ss [][]int, chans []chan int, cs []complex128, s []int, bs []byte, strs []string, bools []bool, ptrs []*pair, pairs []pair, grids []grid, durs []Dur, fs []float64, errs []error, ifaces []any, fns []func(), c *Cache, ms []map[string]int, levels []Level, hex []uint8) {
	for i := range s { // want `^loop zeroes every element of s one at a time; use clear\(s\) \(Go 1.21\)$`
		s[i] = 0
	}
	for i := range bs { // want `use clear\(bs\)`
		bs[i] = 0
	}
	for i := range strs { // want `use clear\(strs\)`
		strs[i] = ""
	}
	for i := range bools { // want `use clear\(bools\)`
		bools[i] = false
	}
	for i := range ptrs { // want `use clear\(ptrs\)`
		ptrs[i] = nil
	}
	for i := range pairs { // want `use clear\(pairs\)`
		pairs[i] = pair{}
	}
	for i := range grids { // want `use clear\(grids\)`
		grids[i] = grid{}
	}
	for i := range durs { // want `use clear\(durs\)`
		durs[i] = 0
	}
	for i := range fs { // want `use clear\(fs\)`
		fs[i] = 0.0
	}
	for i := range errs { // want `use clear\(errs\)`
		errs[i] = nil
	}
	for i := range ifaces { // want `use clear\(ifaces\)`
		ifaces[i] = nil
	}
	for i := range fns { // want `use clear\(fns\)`
		fns[i] = nil
	}
	for i := range c.items { // want `use clear\(c\.items\)`
		c.items[i] = 0
	}
	for i := 0; i < len(s); i++ { // want `use clear\(s\)`
		s[i] = 0
	}
	for i, _ := range hex { // want `use clear\(hex\)`
		hex[i] = 0x0
	}
	for i := range ss { // want `use clear\(ss\)`
		ss[i] = nil
	}
	for i := range ms { // want `use clear\(ms\)`
		ms[i] = nil
	}
	for i := range chans { // want `use clear\(chans\)`
		chans[i] = nil
	}
	for i := range cs { // want `use clear\(cs\)`
		cs[i] = 0i
	}
}

func notZero(s []int, strs []string, ifaces []any, ms []map[string]int, ss [][]int, ptrs []*pair, pairs []pair, levels []Level, other []int, x int) {
	for i := range s { // not zero
		s[i] = 1
	}
	for i := range s {
		s[i] = -1
	}
	for i := range s {
		s[i] = x
	}
	for i := range s {
		s[i] = i
	}
	for i := range s { // a call
		s[i] = zero()
	}
	for i := range strs {
		strs[i] = "x"
	}
	for i := range ifaces { // an int 0 is not the nil interface
		ifaces[i] = 0
	}
	for i := range ifaces {
		ifaces[i] = ""
	}
	for i := range ifaces { // false stored in an any is not the nil interface
		ifaces[i] = false
	}
	for i := range ifaces { // nor is an empty struct
		ifaces[i] = pair{}
	}
	for i := range s { // two assignments
		s[i], x = 0, 1
	}
	for i := range ms { // an empty map is not the nil map
		ms[i] = map[string]int{}
	}
	for i := range ss { // an empty slice is not the nil slice
		ss[i] = []int{}
	}
	for i := range ptrs {
		ptrs[i] = &pair{}
	}
	for i := range pairs { // not an empty literal
		pairs[i] = pair{a: 0}
	}
	for i := range levels { // a named constant may be re-pointed later
		levels[i] = LevelUnknown
	}
	for i := range s { // a different slice
		other[i] = 0
	}
	for i := range s {
		s[i+1] = 0
	}
	for i := range s { // more than the assignment
		s[i] = 0
		x++
	}
	for i := range s { // op-assign
		s[i] += 0
	}
	for i := range s { // conditional
		if x > 0 {
			s[i] = 0
		}
	}
	for i := range s[:3] { // range expression differs from the indexed one
		s[i] = 0
	}
	for i := range s[:3] {
		s[:3][i] = 0
	}
	var j int
	for j = range s { // assigned, not defined
		s[j] = 0
	}
	for i := 1; i < len(s); i++ { // does not start at 0
		s[i] = 0
	}
	for i := 0; i < len(s)-1; i++ { // stops early
		s[i] = 0
	}
	for i := 0; i < len(s); i += 2 { // strided
		s[i] = 0
	}
}

func arrays(arr [4]int, p *[4]int, str string, m map[int]int) {
	for i := range arr { // clear does not take arrays
		arr[i] = 0
	}
	for i := range p {
		p[i] = 0
	}
	for i := range m { // not a slice
		m[i] = 0
	}
}

func generics[S ~[]int](s S, g []int) {
	for i := range s { // type parameters are skipped
		s[i] = 0
	}
	for i := range g { // want `use clear\(g\)`
		g[i] = 0
	}
}

func getSlice() []int { return nil }

func effects() {
	for i := range getSlice() { // the range expression has an effect
		getSlice()[i] = 0
	}
}

func shadowedClearSlice(s []int) {
	clear := 1
	_ = clear
	for i := range s { // clear is not the builtin here
		s[i] = 0
	}
}

// A conversion is not a zero literal (design §5.1 Ignores).
func conversionZero(levels []Level, durs []Dur) {
	for i := range levels {
		levels[i] = Level(0)
	}
	for i := range durs {
		durs[i] = Dur(0)
	}
}

// The condition is inside the loop's scope, so the i in ss[i] is the loop's
// own: every pass clears a different row.
func sliceNamesIndex(ss [][]int) {
	for i := 0; i < len(ss[i]); i++ {
		ss[i][i] = 0
	}
}
