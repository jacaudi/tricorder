package one

// inTest is declared in a test file: never reported.
func inTest[T any]() {}

func useTest() {
	inTest[int]()
	_ = Shared(2)
	viaTest[string]()
	ownTest[Thing]()
}

// FromTest is a method of Box declared in a test file, under another name for
// the receiver's type parameter: only the test variant knows it.
func (b Box[V]) FromTest() V { return b.v }
