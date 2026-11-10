package a

import "time"

// Perm is a bit-flag enum: 1 << iota counts as iota.
type Perm uint8

const (
	Read Perm = 1 << iota
	Write
)

const ( // want `constants of Perm are declared in more than one iota block`
	Exec Perm = 1 << iota
)

// A second block of another type is not a second block of this one.
type Color int

const (
	Red Color = iota
	Green
)

// One block with two types: only the repeated type is reported.
type Size int

const ( // want `constants of Color are declared in more than one iota block`
	Small Size = iota
	Big
	Dark Color = iota
)

// Untyped and predeclared-type iota constants have no named type.
const (
	one = iota
	two
)

const (
	three int = iota
	four
)

const (
	five int = iota
)

// A float type is not an integer enum.
type Ratio float64

const (
	Half Ratio = iota
	Whole
)

const (
	Double Ratio = iota
)

// A foreign named integer type counts like a local one.
const (
	Tick time.Duration = iota
	Tock
)

const ( // want `constants of Duration are declared in more than one iota block`
	Tack time.Duration = iota
)

// An alias of the type is the type.
type Shade = Color

const ( // want `constants of Color are declared in more than one iota block`
	Blue Shade = iota
)

// A block that mentions iota only in an unrelated constant does not count for T.
const (
	Seven Color = 7
	_           = iota
)

// A constant block inside a function is not package-level.
func local() {
	const (
		L1 Level = iota
		L2
	)
	const L3 Level = iota
	_, _, _ = L1, L2, L3
}

// A shadowed iota is not iota.
func shadow() {
	iota := 2
	const Shadowed Level = 3
	_ = iota
}
