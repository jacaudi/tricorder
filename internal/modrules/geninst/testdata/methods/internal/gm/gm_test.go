package gm

// inTest is a generic method declared in a test file: never reported.
func (b Box[T]) inTest[U any](u U) U { return u }

func useTest() { _ = Box[int]{}.inTest(1) }
