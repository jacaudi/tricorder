package ring

// Ring is the only exported type and is named after the package.
type Ring struct{}

// helper is unexported and does not count as a type.
type helper struct{}

// NewRing is the Effective Go case.
func NewRing() *Ring { return &Ring{} } // want `^constructor NewRing repeats the package name; call it New \(Effective Go: package names\)$`

// New_Ring has an underscore before the package name's end; the advice is the same.
func New_Ring() *Ring { return &Ring{} } // want `^constructor New_Ring repeats the package name; call it New \(Effective Go: package names\)$`

// NewRingBuffer has a rest, so it is Google style's.
func NewRingBuffer() *Ring { return &Ring{} } // want `^NewRingBuffer repeats the package name; call it NewBuffer \(Google style: repetitive with package\)$`

func (helper) use() {}
