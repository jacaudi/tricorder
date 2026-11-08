package fixture

// Gauge holds a level.
type Gauge struct{ n int }

func (x *Gauge) Level() int { return x.n } // x does not abbreviate Gauge
