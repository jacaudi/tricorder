package a

// Level is split over three const blocks.
type Level int

const (
	Debug Level = iota
	Info
)

const ( // want `constants of Level are declared in more than one iota block; keep the enum in one grouped const block \(go-standards §4\.2\)`
	Warn Level = iota
	Err
)

// A single constant is a block too, and a later one is reported as well.
const Fatal Level = iota // want `constants of Level are declared in more than one iota block`

// An explicit value is not an iota run.
const Silent Level = 99

// A block of explicit values is not an iota run either.
const (
	Quiet Level = 100
	Loud  Level = 101
)
