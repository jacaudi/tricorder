package a

func probe(int) {}

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

func (c counter) get() int { return c.n }

func cases(param int) {
	plain := 1
	probe(plain) // want `^not escaped$`

	captured := 2
	_ = func() int { return captured }
	probe(captured) // want `^escaped$`

	written := 3
	_ = func() { written = 4 }
	probe(written) // want `^escaped$`

	capturedParam := param
	_ = func() int { return param }
	probe(capturedParam) // want `^not escaped$`
	probe(param)         // want `^escaped$`

	addressed := 5
	_ = &addressed
	probe(addressed) // want `^escaped$`

	var c counter
	_ = &c.n
	probe(c.n) // want `^escaped$`

	var viaMethod counter
	viaMethod.inc()
	probe(viaMethod.n) // want `^escaped$`

	var valueMethod counter
	_ = valueMethod.get()
	probe(valueMethod.n) // want `^not escaped$`

	var arr [4]int
	_ = arr[:]
	probe(arr[0]) // want `^escaped$`

	func() {
		inner := 6
		probe(inner) // want `^not escaped$`
	}()

	outer := 7
	func() {
		inner := outer
		probe(inner) // want `^not escaped$`
	}()
	probe(outer) // want `^escaped$`
}
