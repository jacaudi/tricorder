package a

import "a/other"

type T struct {
	f int
	p *T
}

func (T) M() int { return 0 }

const c = 3

const typed int64 = 3

var global int

func same(a, b any)          {}
func pure(e any)             {}
func isint(e any, n int64)   {}
func pair(key string, e any) {}
func call() int              { return 0 }

func accepted(x, y int, t T, p, q *T, s, u []int, m map[string]int, b bool, arr [3]int) {
	same(x, x)               // want `^same$`
	same(x, y)               // want `^not same$`
	same((x), x)             // want `^same$`
	same(global, global)     // want `^same$`
	same(call, call)         // want `^same$`
	same(nil, nil)           // want `^same$`
	same(c, c)               // want `^same$`
	same(c, 3)               // want `^same$`
	same(c, 4)               // want `^not same$`
	same(typed, 3)           // want `^not same$`
	same(c, x)               // want `^not same$`
	same(other.C, 3)         // want `^same$`
	same(t.f, t.f)           // want `^same$`
	same(t.f, t.p.f)         // want `^not same$`
	same(p.f, p.f)           // want `^same$`
	same(other.V, other.V)   // want `^same$`
	same(other.V, other.W)   // want `^not same$`
	same(other.V, t.f)       // want `^not same$`
	same(s[x], s[x])         // want `^same$`
	same(s[x], s[y])         // want `^not same$`
	same(m["k"], m["k"])     // want `^same$`
	same(*p, *p)             // want `^same$`
	same(*p, *q)             // want `^not same$`
	same(s[x], u[x])         // want `^not same$`
	same(-x, -y)             // want `^not same$`
	same(x+y, y+y)           // want `^not same$`
	same(x+y, x+x)           // want `^not same$`
	same(int64(x), int64(y)) // want `^not same$`
	same(len(s), len(u))     // want `^not same$`
	same(t.f, t.p)           // want `^not same$`
	same(-x, -x)             // want `^same$`
	same(+x, +x)             // want `^same$`
	same(-x, +x)             // want `^not same$`
	same(!b, !b)             // want `^same$`
	same(^x, ^x)             // want `^same$`
	same(x+y, x+y)           // want `^same$`
	same(x+y, y+x)           // want `^not same$`
	same(x+y, x-y)           // want `^not same$`
	same(int64(x), int64(x)) // want `^same$`
	same(int64(x), int32(x)) // want `^not same$`
	same(len(s), len(s))     // want `^same$`
	same(cap(s), cap(s))     // want `^same$`
	same(len(s), cap(s))     // want `^not same$`
	same(len(arr), 3)        // want `^same$`
	same(x, s)               // want `^not same$`
	same(*p, p)              // want `^not same$`
	same(s[x], m)            // want `^not same$`
	same(-x, x)              // want `^not same$`
	same(x+y, x)             // want `^not same$`
	same(len(s), x)          // want `^not same$`
	same(t.f, x)             // want `^not same$`
}

func rejected(x int, t T, s []int, ch chan int) {
	same(t.M, t.M)                               // want `^not same$`
	same(&x, &x)                                 // want `^not same$`
	same(<-ch, <-ch)                             // want `^not same$`
	same(s[1:], s[1:])                           // want `^not same$`
	same(T{}, T{})                               // want `^not same$`
	same(func() {}, func() {})                   // want `^not same$`
	same(call(), call())                         // want `^not same$`
	same(other.Generic[int], other.Generic[int]) // want `^not same$`
	same(min(x, 1), min(x, 1))                   // want `^not same$`
	same(len(s), cap(s[:]))                      // want `^not same$`
}

func shadow(x int) {
	pair("shadow", x)
	{
		x := 2
		pair("shadow", x) // want `^not same$`
	}
	pair("again", x)
	pair("again", x) // want `^same$`
}

func pureAndConst(x int, s []int, arr [3]int) {
	pure(x)            // want `^pure$`
	pure(s[x])         // want `^pure$`
	pure(call())       // want `^not pure$`
	isint(3, 3)        // want `^int 3$`
	isint((3), 3)      // want `^int 3$`
	isint(0x3, 3)      // want `^int 3$`
	isint(3, 4)        // want `^not int 4$`
	isint(c, 3)        // want `^not int 3$`
	isint(len(arr), 3) // want `^not int 3$`
	isint(1+2, 3)      // want `^not int 3$`
	isint(x, 3)        // want `^not int 3$`
	isint(3.0, 3)      // want `^not int 3$`
	isint("s", 3)      // want `^not int 3$`
	isint(-1, -1)      // want `^int -1$`
	isint((-(1)), -1)  // want `^int -1$`
	isint(-1, 1)       // want `^not int 1$`
	isint(+1, -1)      // want `^not int -1$`
	isint(-c, -3)      // want `^not int -3$`
	isint(1, -1)       // want `^not int -1$`
}

// F is a func type: F(h) converts h, g(h) calls g, a variable of type F.
// Same is false in both orders.
type F func(any) any

func conversionAgainstCall(g F, h func(any) any) {
	same(F(h), g(h)) // want `^not same$`
	same(g(h), F(h)) // want `^not same$`
	same(F(h), F(h)) // want `^same$`
}
