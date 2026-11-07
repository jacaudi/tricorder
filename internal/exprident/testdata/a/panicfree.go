package a

func panicfree(e any) {}

type pfT struct {
	n int
	f float64
	s string
}

type pfEmbed struct{ *pfT }

func (pfT) val() int { return 0 }

type pfI interface{ get() int }

func panicfrees(
	x, y int, f, g float64, s string, sl []int, arr [4]int, pa *[4]int, m map[string]int,
	t pfT, p *pfT, e pfEmbed, i pfI, a, b any, u uint, ch chan int,
) {
	panicfree(x + y*2)             // want `^panic free$`
	panicfree(t.n + len(s))        // want `^panic free$`
	panicfree(m["k"])              // want `^panic free$`
	panicfree(t.val)               // want `^panic free$`
	panicfree(f / g)               // want `^panic free$`
	panicfree(x / 2)               // want `^panic free$`
	panicfree(x % 7)               // want `^panic free$`
	panicfree(x << 3)              // want `^panic free$`
	panicfree(x << u)              // want `^panic free$`
	panicfree(a == nil)            // want `^panic free$`
	panicfree(int64(x))            // want `^panic free$`
	panicfree(&t)                  // want `^panic free$`
	panicfree(pfT{n: 1})           // want `^panic free$`
	panicfree(i == nil)            // want `^panic free$`
	panicfree(s + "x")             // want `^panic free$`
	panicfree(pfT.val)             // want `^panic free$`
	panicfree(1 / 2)               // want `^panic free$`
	panicfree(*p)                  // want `^not panic free$`
	panicfree(p.n)                 // want `^not panic free$`
	panicfree(e.n)                 // want `^not panic free$`
	panicfree(p.val)               // want `^not panic free$`
	panicfree(i.get)               // want `^not panic free$`
	panicfree(sl[x])               // want `^not panic free$`
	panicfree(arr[x])              // want `^not panic free$`
	panicfree(pa[x])               // want `^not panic free$`
	panicfree(s[x])                // want `^not panic free$`
	panicfree(sl[x:])              // want `^not panic free$`
	panicfree(s[:x])               // want `^not panic free$`
	panicfree(a.(string))          // want `^not panic free$`
	panicfree(x / y)               // want `^not panic free$`
	panicfree(x % y)               // want `^not panic free$`
	panicfree(x / (y - y))         // want `^not panic free$`
	panicfree(x << x)              // want `^not panic free$`
	panicfree(a == b)              // want `^not panic free$`
	panicfree([4]int(sl))          // want `^not panic free$`
	panicfree((*[4]int)(sl))       // want `^not panic free$`
	panicfree(len(sl) + sl[0])     // want `^not panic free$`
	panicfree(pfNext())            // want `^not panic free$`
	panicfree(<-ch)                // want `^not panic free$`
	panicfree(func() int { return x }) // want `^not panic free$`
	panicfree([]*pfT{p})           // want `^panic free$`
}

func pfNext() int { return 0 }

func panicfreeGeneric[S ~[]int, M ~map[string]int](s S, m M, k int, n int) {
	panicfree(m["k"]) // want `^not panic free$`
	panicfree(s[k])   // want `^not panic free$`
}
