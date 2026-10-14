package a

func indexable(e any) {}

func indexed(p *[]int, s []int, x int, t T, b bool) {
	indexable(s)      // want `^s$`
	indexable(t.f)    // want `^t\.f$`
	indexable(s[1:])  // want `^s\[1:\]$`
	indexable(*p)     // want `^\(\*p\)$`
	indexable((*p))   // want `^\(\*p\)$`
	indexable(-x)     // want `^\(-x\)$`
	indexable(!b)     // want `^\(!b\)$`
	indexable(x + 1)  // want `^\(x \+ 1\)$`
	indexable(call()) // want `^call\(\)$`
}
