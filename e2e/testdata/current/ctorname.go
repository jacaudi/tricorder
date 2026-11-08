package fixture

// Dial shows a reading.
type Dial struct{ n int }

// NewFixtureDial returns a Dial.
func NewFixtureDial() *Dial { return &Dial{} } // repeats the package name
