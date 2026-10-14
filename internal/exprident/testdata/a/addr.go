package a

import "a/other"

type Val struct {
	n   int
	arr [2]int
	in  Inner
	ptr *Inner
	fn  func()
}

func (v *Val) Ptr() int  { return 0 }
func (v Val) Plain() int { return 0 }
func (i *Inner) Bump()   {}

type Embeds struct{ *Inner }

func addr(e any)       {}
func part(root, e any) {}

func addresses(v Val, pv *Val, a [3]int, pa *[3]int, s []int, e Embeds, ch chan int) {
	addr(&v)         // want `^address of v$`
	addr(&v.n)       // want `^address of v\.n$`
	addr(-v.n)       // want `^no address$`
	addr(<-ch)       // want `^no address$`
	addr(v.Ptr)      // want `^address of v$`
	addr(v.in.Bump)  // want `^address of v\.in$`
	addr(v.Plain)    // want `^no address$`
	addr(pv.Ptr)     // want `^no address$`
	addr(v.ptr.Bump) // want `^no address$`
	addr(e.Bump)     // want `^no address$`
	addr(a[:])       // want `^address of a$`
	addr(v.arr[1:])  // want `^address of v\.arr$`
	addr(pa[:])      // want `^no address$`
	addr(s[1:])      // want `^no address$`
	addr(v)          // want `^no address$`
	addr(v.fn)       // want `^no address$`
}

func parts(v Val, pv *Val, a [3]int, s []int, x int) {
	part(v, v)         // want `^part$`
	part(v, (v))       // want `^part$`
	part(v, (v.n))     // want `^part$`
	part(v, v.n)       // want `^part$`
	part(v, v.in.n)    // want `^part$`
	part(v, v.arr[1])  // want `^part$`
	part(v, v.arr[x])  // want `^part$`
	part(v, v.ptr.n)   // want `^not part$`
	part(pv, pv.n)     // want `^not part$`
	part(a, a[0])      // want `^part$`
	part(s, s[0])      // want `^not part$`
	part(v, x)         // want `^not part$`
	part(v.in, v.in.n) // want `^part$`
	part(v.in, v.n)    // want `^not part$`
}

// Counter's pointer receiver is spelled through an alias.
type Counter struct{ n int }

type CounterPtr = *Counter

func (c CounterPtr) Inc() {}

// A type parameter may be an array: slicing one, or indexing one, counts.
func generic[A ~[4]byte, S ~[]byte](a A, s S, str string, c Counter, pc *Counter, x int) {
	addr(a[:])       // want `^address of a$`
	addr(s[:])       // want `^address of s$`
	addr(str[1:])    // want `^no address$`
	addr(c.Inc)      // want `^address of c$`
	addr(pc.Inc)     // want `^no address$`
	part(a, a[x])    // want `^part$`
	part(x, other.V) // want `^not part$`
}
