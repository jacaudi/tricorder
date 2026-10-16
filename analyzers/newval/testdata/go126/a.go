package a

import "time"

type Config struct {
	Timeout *int
	Name    *string
	Delay   *time.Duration
	Debug   *bool
}

const limit = 10

func literals() Config {
	timeout := 30
	name := "svc"
	return Config{Timeout: &timeout, Name: &name} // want `timeout is declared only to take its address; use new\(30\)` `name is declared only to take its address; use new\("svc"\)`
}

func negative() *int {
	n := -1
	return &n // want `n is declared only to take its address; use new\(-1\)`
}

func namedConstant() Config {
	d := time.Second
	on := true
	return Config{Delay: &d, Debug: &on} // want `d is declared only to take its address; use new\(time.Second\)` `on is declared only to take its address; use new\(true\)`
}

func loop() []*int {
	var ps []*int
	x := 0
	for range 3 {
		ps = append(ps, &x)
	}
	return ps
}

func closure() func() *int {
	x := 0
	return func() *int { return &x }
}

func withGoto() []*int {
	var ps []*int
	x := 0
again:
	ps = append(ps, &x)
	if len(ps) < 3 {
		goto again
	}
	return ps
}

func shadowedNew() *int {
	new := func(int) *int { return nil }
	x := 1
	_ = new
	return &x
}

func shadowedIdent() *int {
	x := limit
	if limit := 20; limit > 0 {
		return &x
	}
	return nil
}

// A non-constant initializer whose &x is in the next statement (Phase 4
// design §7.3, D143).
func nonConstant() *time.Time {
	start := time.Now()
	return &start // want `start is declared only to take its address; use new\(time.Now\(\)\) \(Go 1.26\)$`
}

func usedTwice() *int {
	x := 1
	_ = x
	return &x
}

func sharedLine() (*int, int) {
	x := 30; y := 2
	return &x, y // want `x is declared only to take its address; use new\(30\)`
}

func reassignedSource(n int) *int {
	x := n
	n = 2
	_ = n
	return &x
}

func side() {}

func commentBefore() *int {
	/* note
	*/ x := 30
	side()
	return &x // want `x is declared only to take its address; use new\(30\)`
}

func commentAfter() *int {
	x := 40 /* note
	*/
	side()
	return &x // want `x is declared only to take its address; use new\(40\)`
}

func commentAbove() *int {
	// timeout is the request budget in seconds
	timeout := 30
	return &timeout // want `timeout is declared only to take its address; use new\(30\)`
}

// A label used only by break cannot re-run &x; only a goto can.
func labeledBreak(xs []int) *int {
outer:
	for range xs {
		break outer
	}
	x := 1
	return &x // want `x is declared only to take its address; use new\(1\)`
}
