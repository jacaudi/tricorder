package fixture

// initstylePoint is a coordinate.
type initstylePoint struct{ x, y int }

// initstyleOrigin spells out a zero struct with an empty literal; initstyle
// wants var p initstylePoint.
func initstyleOrigin() initstylePoint {
	p := initstylePoint{}
	return p
}
