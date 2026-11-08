package fixture

// Cell holds a value.
type Cell struct{ v int }

func (c *Cell) GetValue() int { return c.v } // Get prefix on a getter
