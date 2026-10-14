package a

import "a/other"

type Inner struct{ n int }

type Outer struct {
	Inner
	val Inner
	ptr *Inner
}

type Wrap struct {
	*Inner
}

func ref(e any) {}

func refs(x int, o Outer, po *Outer, w Wrap, s []int, p *int) {
	ref(x)           // want `^ref direct$`
	ref((x))         // want `^ref direct$`
	ref(other.V)     // want `^ref direct$`
	ref(o.val)       // want `^ref direct$`
	ref(o.val.n)     // want `^ref direct$`
	ref((o).val.n)   // want `^ref direct$`
	ref(o.n)         // want `^ref direct$`
	ref(po)          // want `^ref direct$`
	ref(po.val)      // want `^ref indirect$`
	ref(po.val.n)    // want `^ref indirect$`
	ref(o.ptr)       // want `^ref direct$`
	ref(o.ptr.n)     // want `^ref indirect$`
	ref(w.n)         // want `^ref indirect$`
	ref(w.Inner)     // want `^ref direct$`
	ref(call())      // want `^not ref$`
	ref(s[0])        // want `^not ref$`
	ref(s[1:])       // want `^not ref$`
	ref(*p)          // want `^not ref$`
	ref(int64(x))    // want `^not ref$`
	ref(o.ptr.n + 1) // want `^not ref$`
	ref(s[0:1][0])   // want `^not ref$`
	ref(Outer{}.val) // want `^not ref$`
}
