package a

type T struct{ s []int }

func loops(s, t []int, arr [3]int, p *[3]int, str string, m map[int]int, x T) {
	for i := range s { // want `^index loop i over s$`
		_ = i
	}
	for i, v := range s { // want `^index loop i over s value v$`
		_, _ = i, v
	}
	for i, _ := range s { // want `^index loop i over s$`
		_ = i
	}
	for i := range len(s) { // want `^index loop i over s$`
		_ = i
	}
	for i := 0; i < len(s); i++ { // want `^index loop i over s$`
		_ = i
	}
	for i := 0; i < len(t); i++ { // want `^index loop i over t$`
		_ = i
	}
	for i := range x.s { // want `^index loop i over x.s$`
		_ = i
	}
	for i := range s { // want `^index loop i over s$`
		_ = i
	}
}

type Grid struct{ cells [4]int }

type Row [5]byte

func arrays(arr [3]int, p *[3]int, g Grid, pg *Grid, row *Row) {
	for i := range arr { // want `^index loop i over arr array$`
		_ = i
	}
	for i, v := range arr { // want `^index loop i over arr value v array$`
		_, _ = i, v
	}
	for i := range len(arr) { // want `^index loop i over arr array$`
		_ = i
	}
	for i := 0; i < len(arr); i++ { // want `^index loop i over arr array$`
		_ = i
	}
	for i := range p { // want `^index loop i over p array$`
		_ = i
	}
	for i := range len(p) { // want `^index loop i over p array$`
		_ = i
	}
	for i := 0; i < len(p); i++ { // want `^index loop i over p array$`
		_ = i
	}
	for i := range g.cells { // want `^index loop i over g.cells array$`
		_ = i
	}
	for i := range pg.cells { // want `^index loop i over pg.cells array$`
		_ = i
	}
	for i := range row { // want `^index loop i over row array$`
		_ = i
	}
}

func notIndexLoops(s []int, fa func() [3]int, fp func() *[3]int, str string, m map[int]int, f func() []int) {
	for i := range s[1:] { // want `^not index loop$`
		_ = i
	}
	for i := range f() { // want `^not index loop$`
		_ = i
	}
	for i := range fa() { // want `^not index loop$`
		_ = i
	}
	for i := range fp() { // want `^not index loop$`
		_ = i
	}
	for i := range str { // want `^not index loop$`
		_ = i
	}
	for i := range m { // want `^not index loop$`
		_ = i
	}
	for _, v := range s { // want `^not index loop$`
		_ = v
	}
	for range s { // want `^not index loop$`
	}
	for i := range len(fa()) { // want `^not index loop$`
		_ = i
	}
	for i := range 10 { // want `^not index loop$`
		_ = i
	}
	var i int
	for i = range s { // want `^not index loop$`
	}
	for i = 0; i < len(s); i++ { // want `^not index loop$`
	}
	for j := 0; j <= len(s); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 1; j < len(s); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); j += 1 { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); j-- { // want `^not index loop$`
		_ = j
	}
	for j := 0; len(s) > j; j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; i < len(s); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); i++ { // want `^not index loop$`
		_ = j
	}
	for j, k := 0, 0; j < len(s); j++ { // want `^not index loop$`
		_ = k
	}
	for j := 0; j < len(fp()); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < 3; j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(f()); j++ { // want `^not index loop$`
		_ = j
	}
	for j := 0; j < len(s); { // want `^not index loop$`
		_ = j
	}
	for j := 0; ; j++ { // want `^not index loop$`
		_ = j
	}
	for { // want `^not index loop$`
	}
}

func shadowedLen(s []int) {
	len := func([]int) int { return 0 }
	for i := 0; i < len(s); i++ { // want `^not index loop$`
		_ = i
	}
}

const zero = 0

// A named start is not the literal 0 (D144).
func namedStart(s []int) {
	for i := zero; i < len(s); i++ { // want `^not index loop$`
		_ = i
	}
}

// The condition is inside the loop's scope, so the i in ss[i] is the loop's
// own (the slice names the index).
func sliceNamesIndex(ss [][]int) {
	for i := 0; i < len(ss[i]); i++ { // want `^not index loop$`
		_ = i
	}
}
