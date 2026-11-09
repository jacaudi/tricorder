package kinds

// InTest is declared in a test file.
type InTest interface{ A() }

func useInTest(InTest) {}
