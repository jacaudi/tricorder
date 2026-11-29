package a

import gosync "sync"

// sync is unbound here, so a suggestion can import it.
func aliased() func() {
	var once gosync.Once
	return func() {
		once.Do(func() {}) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
}

// A local sync shadows the package the message names: still reported, as
// modernize does (D5).
func shadowed() func() {
	sync := 1
	_ = sync
	var once gosync.Once
	return func() {
		once.Do(func() {}) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
}
