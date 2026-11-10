package imp

// NewImp would collide with the import named New in imp.go: a file's imports
// share the package block's names across files.
func NewImp() *Imp { return nil }

// NewImpOther has a free advised name.
func NewImpOther() *Imp { return nil } // want `^NewImpOther repeats the package name; call it NewOther \(Google style: repetitive with package\)$`
