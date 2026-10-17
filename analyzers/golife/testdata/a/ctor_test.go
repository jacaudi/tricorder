package a

// nogoinctor does not check _test.go files, so golife judges a constructor
// declared in one.
func NewFake() *Worker {
	go work() // want `^goroutine has no way to stop or be waited for;`
	return &Worker{}
}
