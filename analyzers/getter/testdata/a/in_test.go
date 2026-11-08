package a

type tcase struct{}

// Test files are checked too.
func (tcase) GetTcase() int { return 0 } // want `^GetTcase has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
