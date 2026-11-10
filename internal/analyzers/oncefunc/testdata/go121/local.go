package a

import "sync"

// A literal that is not kept for later calls: run at once, started as a
// goroutine, or passed on.
func notKept(ch chan int, run func(func())) {
	var a, b, c sync.Once
	func() {
		a.Do(func() { close(ch) })
	}()
	go func() {
		b.Do(func() { close(ch) })
	}()
	run(func() {
		c.Do(func() { close(ch) })
	})
}

// The Once is used outside the literal.
func usedOutside() func() {
	var once sync.Once
	once.Do(setup)
	return func() { once.Do(func() {}) }
}

// A literal evaluated on every iteration of a loop, or on every call of an
// enclosing literal, shares the Once declared outside it: one sync.OnceFunc
// per evaluation would run the function once per closure, not once.
func inLoop(chs []chan int) []func() {
	var once sync.Once
	var fns []func()
	for range chs {
		f := func() {
			once.Do(func() { setup() })
		}
		fns = append(fns, f)
	}
	return fns
}

func inLiteral() func() func() {
	var once sync.Once
	return func() func() {
		return func() {
			once.Do(func() { setup() })
		}
	}
}

// The same for a result variable declared outside the loop: each closure's
// Once sets the one shared variable.
func sharedResult(n int) []func() *Config {
	var c *Config
	var fns []func() *Config
	for i := 0; i < n; i++ {
		var once sync.Once
		fns = append(fns, nil)
		get := func() *Config {
			once.Do(func() { c = load() })
			return c
		}
		fns[len(fns)-1] = get
	}
	return fns
}

// A local result variable read elsewhere, or with an initial value.
func localRead() (func() *Config, *Config) {
	var once sync.Once
	var c *Config
	get := func() *Config {
		once.Do(func() { c = load() })
		return c
	}
	return get, c
}

func localInit() func() *Config {
	var once sync.Once
	c := &Config{}
	return func() *Config {
		once.Do(func() {})
		return c
	}
}

// A local Once declared with := sync.Once{} has an initial value.
func localLit() func() {
	once := sync.Once{}
	return func() { once.Do(func() {}) }
}

// A parameter is set by the caller: a Once passed in may already have run,
// and a result variable passed in already holds a value.
func onceParam(once sync.Once) func() {
	return func() { once.Do(func() {}) }
}

func paramResult(c *Config) func() *Config {
	var once sync.Once
	return func() *Config {
		once.Do(func() { c = load() })
		return c
	}
}

// A backward goto evaluates the literal on every pass, as a loop does.
func gotoLoop(chs []chan int) []func() {
	var once sync.Once
	var fns []func()
	i := 0
again:
	f := func() {
		once.Do(func() { setup() })
	}
	fns = append(fns, f)
	i++
	if i < len(chs) {
		goto again
	}
	return fns
}
