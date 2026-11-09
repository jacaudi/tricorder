package testonly

func useInTest(w Walker) { w.Walk("") }

// Helper is exported from a test file: that is not API, so Walker is still
// reported.
func Helper(w Walker) { w.Walk("") }
