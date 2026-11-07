package a

import "math"

const Limit = 1

var variable = 2

type T struct{ Limit int }

func probe(any) {}

func f(t T) {
	const local = 3
	probe(Limit)         // want `const Limit`
	probe((Limit))       // want `const Limit`
	probe(local)         // want `const local`
	probe(math.MaxInt64) // want `const MaxInt64`
	probe(true)          // want `const true`
	probe(variable)      // want `none`
	probe(t.Limit)       // want `none`
	probe(Limit + 1)     // want `none`
	probe(1)             // want `none`
	probe(f)             // want `none`
}
