package a

import (
	"encoding/json"
	"fmt"
	"time"
	"unsafe"
)

type Row struct {
	Name    string
	Expires *time.Time
	Count   *int
}

type issue struct{ line int }

type matcher struct{}

func (matcher) matches(*issue) bool { return true }

type store struct{ n int }

func (s *store) put(*int) {}

func use(...any)           {}
func use2(*int) bool       { return true }
func compute() int         { return 1 }
func mutate()              {}
func two() (int, int)      { return 1, 2 }
func run(f func() int) int { return f() }

type flag bool

// --- reported: S2, the next statement, takes &x and nothing in it can move
// relative to the initializer (condition 6) ---

func callReturn() *int {
	x := compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\) \(Go 1.26\)$`
}

func methodResult(a fmt.Stringer) *string {
	s := a.String()
	return &s // want `s is declared only to take its address; use new\(a.String\(\)\)`
}

func receive(ch chan int) *int {
	x := <-ch
	return &x // want `x is declared only to take its address; use new\(<-ch\)`
}

func deref(p *issue) *issue {
	c := *p
	return &c // want `c is declared only to take its address; use new\(\*p\)`
}

// S2 kinds: an expression statement, := and = with plain identifiers, var.
func exprStmt() {
	x := compute()
	use2(&x) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func defineP() *int {
	x := compute()
	p := &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

func assignP() *int {
	var p *int
	x := compute()
	p = &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

func varP() *int {
	x := compute()
	var p = &x // want `x is declared only to take its address; use new\(compute\(\)\)`
	return p
}

// (d): constants, types, nil and package-level functions around &x, and
// path callees that are package-level functions or conversions.
func nilSibling() (*int, error) {
	x := compute()
	return &x, nil // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func constantSiblings() ([]byte, error) {
	exp := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	return json.Marshal(Row{Name: "a", Expires: &exp}) // want `exp is declared only to take its address; use new\(time.Date\(2030, 1, 2, 3, 4, 5, 0, time.UTC\)\)`
}

func namedConstantSibling() (*int, int) {
	x := compute()
	return &x, limit // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func pointerLiteral() *Row {
	x := compute()
	return &Row{Name: "b", Count: &x} // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func sliceLiteral() []any {
	x := compute()
	return []any{1, &x, "c"} // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func conversionCallee() unsafe.Pointer {
	x := compute()
	return unsafe.Pointer(&x) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func funcValueSibling() {
	x := compute()
	use(compute, (&x)) // want `x is declared only to take its address; use new\(compute\(\)\)`
}

// (c): an initializer without calls or receives tolerates variable reads
// around &x, and any path callee.
func pureReads(t issue, m matcher, want bool) bool {
	l := t
	use(want, m.matches(&l), t.line) // want `l is declared only to take its address; use new\(t\)`
	return want
}

func pureArithmetic(n int) *int {
	v := n + 1
	return &v // want `v is declared only to take its address; use new\(n \+ 1\)`
}

func conversionThenRead(n int) (*time.Duration, int) {
	d := time.Duration(n)
	return &d, n // want `d is declared only to take its address; use new\(time.Duration\(n\)\)`
}

func lenThenRead(s []int) (*int, []int) {
	n := len(s)
	return &n, s // want `n is declared only to take its address; use new\(len\(s\)\)`
}

func pureConversion(n int, s []int) *time.Duration {
	d := time.Duration(n) + time.Duration(len(s))
	return &d // want `d is declared only to take its address; use new\(time.Duration\(n\) \+ time.Duration\(len\(s\)\)\)`
}

// Declarations: var x = e (never fixed) and var x T = e.
func varNoType() *int {
	var x = compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func varSameType() *int {
	var x int = compute()
	return &x // want `x is declared only to take its address; use new\(compute\(\)\)`
}

func varInterface(err error) *error {
	var e error = err
	return &e // want `e is declared only to take its address; use new\(err\)`
}

// The constant path is unchanged and covers var x = <constant>, diagnostic
// only, at any distance.
func varConstant() *int {
	var x = 30
	mutate()
	return &x // want `x is declared only to take its address; use new\(30\)`
}

// A long or multi-line initializer is shown as new(...) in the message only.
func multiline() *int {
	x := run(func() int {
		return 1
	})
	return &x // want `x is declared only to take its address; use new\(\.\.\.\) \(Go 1.26\)$`
}

// 80 characters are shown; 81 are not.
func longest(aVeryLongArgumentName, anotherVeryLongArgumentName, yetAnotherLongName int) *int {
	x := aVeryLongArgumentName + anotherVeryLongArgumentName + yetAnotherLongName + 12345
	return &x // want `x is declared only to take its address; use new\(aVeryLongArgumentName \+ anotherVeryLongArgumentName \+ yetAnotherLongName \+ 12345\) \(Go 1.26\)$`
}

func tooLong(aVeryLongArgumentName, anotherVeryLongArgumentName, yetAnotherLongName int) *int {
	x := aVeryLongArgumentName + anotherVeryLongArgumentName + yetAnotherLongName + 123456
	return &x // want `x is declared only to take its address; use new\(\.\.\.\) \(Go 1.26\)$`
}

// --- not reported ---

// (a) A statement between the declaration and &x: the call would move.
func gap() *time.Time {
	start := time.Now()
	mutate()
	return &start
}

// (a) S2 of another kind.
func sendStmt(ch chan *int) {
	x := compute()
	ch <- &x
}

func indexTarget(ps []*int, i int) {
	x := compute()
	ps[i] = &x
}

func fieldTarget(r *Row) {
	x := compute()
	r.Count = &x
}

func opAssign(p *uintptr) {
	x := compute()
	*p += uintptr(unsafe.Pointer(&x))
}

// (b) &x is evaluated conditionally, later, or in another block.
func shortCircuit(ok bool) bool {
	x := compute()
	return ok && use2(&x)
}

func inIf(ok bool) *int {
	x := compute()
	if ok {
		return &x
	}
	return nil
}

func inSwitchInit() *int {
	x := compute()
	switch p := &x; {
	case p != nil:
		return p
	}
	return nil
}

func deferred() {
	x := compute()
	defer use(&x)
}

func goStmt() {
	x := compute()
	go use(&x)
}

func mapKey() map[*int]bool {
	x := compute()
	return map[*int]bool{&x: true}
}

func calleeArg() {
	x := compute()
	pick(&x)()
}

func pick(*int) func() { return mutate }

// (c) A call before or after &x may run before a variable read in a call-free
// initializer.
func earlierCallPure(n int) {
	x := n + 1
	use(compute(), &x)
}

func laterCallPure(n int) {
	x := n + 1
	use(&x, compute())
}

func calleeCallPure(n int) {
	x := n + 1
	pickFn()(&x)
}

func pickFn() func(*int) { return func(*int) {} }

// (d) With a call or receive in the initializer: another call, a variable
// read, a method callee, a function-variable callee or a builtin callee.
func earlierCall() {
	x := compute()
	use(compute(), &x)
}

func variableSibling(n int) {
	x := compute()
	use(n, &x)
}

func variableSiblingAfter(n int) {
	x := compute()
	use(&x, n)
}

func methodReceiver(s *store) {
	x := compute()
	s.put(&x)
}

func funcVariable(f func(*int)) {
	x := compute()
	f(&x)
}

func builtinCallee() []*int {
	x := compute()
	return append([]*int(nil), &x)
}

func packageVariable() (*int, *time.Location) {
	x := compute()
	return &x, time.UTC
}

func receiveSibling(ch chan int) (*int, int) {
	x := compute()
	return &x, <-ch
}

func funcLitSibling() {
	x := compute()
	use(&x, func() {})
}

// A composite literal is reported as &T{...} (D2), not new.
func literalInit(n int) *issue {
	x := issue{n}
	return &x // want `x is declared only to take its address; use &issue\{n\} \(Effective Go: composite literals\)`
}

// Declarations that new(e) would not reproduce.
// (Unkeyed: condition 5 already rejects a keyed literal, whose field names do
// not resolve through scope.)

func pointerLiteralInit(n int) **issue {
	x := &issue{n}
	return &x
}

func interfaceType() *fmt.Stringer {
	var x fmt.Stringer = time.Second
	return &x
}

func concreteToInterface(d time.Duration) *fmt.Stringer {
	var x fmt.Stringer = d
	return &x
}

func untypedBool(a, b int) *flag {
	var x flag = a < b
	return &x
}

func shift(n uint) *int64 {
	var x int64 = 1 << n
	return &x
}

func explicitConstant() *int64 {
	var x int64 = 30
	return &x
}

func explicitNamedConstant() *int64 {
	var x int64 = limit
	return &x
}

func nilInit() *error {
	var e error = nil
	return &e
}

func multi() *int {
	x, _ := two()
	return &x
}

func twoNames() *int {
	var x, y = compute(), 2
	_ = y
	return &x
}

func twice() *int {
	x := compute()
	p := &x
	_ = x
	return p
}

// Condition 5: the x in the initializer is the outer x, shadowed at &x.
func shadowedSource(x int) *int {
	{
		x := x + 1
		return &x
	}
}

// Condition 3: new is not the builtin at &x.
func shadowedNewValue() *int {
	new := compute
	x := new()
	return &x
}

// A builtin on the path may not evaluate its argument at all: unsafe.Sizeof
// would drop the nil-pointer panic of *p (probed). Every builtin callee is
// rejected, in both (c) and (d).
func sizeofPure(p *[4]int) uintptr {
	x := *p
	return unsafe.Sizeof(&x)
}

func lenPure(p *[4]int) int {
	x := *p
	return len(&x)
}

func appendPure(n int) []*int {
	x := n + 1
	return append([]*int(nil), &x)
}

func constDecl(p *[4]int) uintptr {
	x := *p
	const size = unsafe.Sizeof(&x)
	return size
}

// An op-assignment reads its target.
func opAssignIdent() uintptr {
	var n uintptr
	x := compute()
	n += uintptr(unsafe.Pointer(&x))
	return n
}

// Only & (of a composite literal) is on the path, no other unary operator.
func negated() int {
	x := compute()
	return -load(&x)
}

func load(p *int) int { return *p }

// (c): a function literal or a receive next to &x.
func funcLitSiblingPure(n int) {
	x := n + 1
	use(&x, func() {})
}

func receiveSiblingPure(n int, ch chan int) (*int, int) {
	x := n + 1
	return &x, <-ch
}

// (d): a receive in the initializer, like a call, allows no read next to &x.
func receiveThenRead(ch chan int, n int) (*int, int) {
	x := <-ch
	return &x, n
}

// A type holding &x in an array length is not on the path.
func arrayLength(p *[4]int) int {
	x := *p
	var a [unsafe.Sizeof(&x)]byte
	return len(a)
}

// (d): a receive next to &x runs before new(e) would, and may block forever.
func nilReceiveSibling() (int, *int) {
	x := compute()
	return <-(chan int)(nil), &x
}

// (d): an operand that may panic is unordered against the calls in e.
func derefSibling() (int, *int) {
	x := compute()
	return *(*int)(nil), &x
}

// (d): an index that may panic is unordered against the calls in e.
func indexSibling() (int, *int) {
	x := compute()
	return []int(nil)[0], &x
}

func ptrOf[T any](p *T) *T { return p }

// An explicitly instantiated generic callee reads no variable (R4).
func genericCallee() *int {
	x := compute()
	return ptrOf[int](&x) // want `x is declared only to take its address; use new\(compute\(\)\)`
}
