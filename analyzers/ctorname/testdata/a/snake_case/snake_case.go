package snake_case

// SnakeCase is the package's only type, spelled without its underscore.
type SnakeCase struct{}

// NewSnakeCase is the sole type's constructor.
func NewSnakeCase() *SnakeCase { return nil } // want `^constructor NewSnakeCase repeats the package name; call it New \(Effective Go: package names\)$`
