package goonly

func started() {} // want `go only`

func startedTwice() {} // want `go only`

func alsoCalled() {} // want `referenced otherwise`

func calledFirst() {} // want `referenced otherwise`

func alsoValue() {} // want `referenced otherwise`

func unreferenced() {} // want `referenced otherwise`

func generic[E any]() {} // want `go only`

type T struct{}

func (T) method() {} // want `go only`

type G[E any] struct{}

func (G[E]) method() {} // want `go only`

func starts() { // want `referenced otherwise`
	go started()
	go startedTwice()
	go (startedTwice)()
	go alsoCalled()
	alsoCalled()
	calledFirst()
	go calledFirst()
	go alsoValue()
	f := alsoValue
	f()
	go generic[int]()
	go T{}.method()
	go G[int]{}.method()
}
