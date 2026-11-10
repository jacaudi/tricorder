package fixture

type speed int

const (
	slow speed = iota
	fast
)

const warp speed = iota

func (s speed) String() string { return [...]string{"slow", "fast", "warp"}[s] }
