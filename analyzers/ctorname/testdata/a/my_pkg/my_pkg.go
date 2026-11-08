package my_pkg

// Thing is a thing.
type Thing struct{}

// NewMyPkg spells the package name without its underscore.
func NewMyPkg() *Thing { return nil } // want `^constructor NewMyPkg repeats the package name; call it New \(Effective Go: package names\)$`
