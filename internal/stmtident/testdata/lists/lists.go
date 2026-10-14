package lists

func f(x int) {
	_ = x // want `^list of 4$`
	if x > 0 {
		_ = x // want `^list of 1$`
	}
	{
		_ = x // want `^list of 2$`
		_ = x
	}
	// The list of a switch body holds its case clauses.
	switch x {
	case 1: // want `^list of 2$`
		_ = x // want `^list of 1$`
	default:
		_ = x // want `^list of 2$`
		_ = x
	}
}

func g(ch chan int) {
	// The list of a select body holds its comm clauses.
	select { // want `^list of 4$`
	case v := <-ch: // want `^list of 1$`
		_ = v // want `^list of 1$`
	}
	fn := func() {
		_ = 1 // want `^list of 1$`
	}
	_ = fn
	for range ch {
		_ = 2 // want `^list of 1$`
	}
}
