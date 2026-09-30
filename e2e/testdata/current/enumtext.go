package fixture

// Mode is an access mode.
type Mode int

const (
	Read Mode = iota
	Write
)

// String returns the mode's name.
func (m Mode) String() string {
	if m == Write {
		return "write"
	}
	return "read"
}
