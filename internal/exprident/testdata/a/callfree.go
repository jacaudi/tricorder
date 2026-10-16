package a

func callfree(e any) {}

func callfreeNext() int { return 0 }

type cfT struct{ n int }

func (cfT) get() int { return 0 }

func callfrees(x int, s []int, t cfT, p *int, ch chan int, f func() int) {
	callfree(x + 1)                   // want `^call free$`
	callfree(t.n * *p)                // want `^call free$`
	callfree(int64(x))                // want `^call free$`
	callfree(len(s) + cap(s))         // want `^call free$`
	callfree(s[x:])                   // want `^call free$`
	callfree(callfreeNext())          // want `^not call free$`
	callfree(t.get())                 // want `^not call free$`
	callfree(f())                     // want `^not call free$`
	callfree(min(x, 1))               // want `^not call free$`
	callfree(<-ch)                    // want `^not call free$`
	callfree(x + int(float64(<-ch)))  // want `^not call free$`
	callfree(func() int { return x }) // want `^not call free$`
}
