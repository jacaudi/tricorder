package fixture

// ResultnameBox holds a value.
type ResultnameBox struct{ v int }

// ResultnameNew builds a box; resultname wants a name other than the type's.
func ResultnameNew(v int) (resultnameBox *ResultnameBox) {
	return &ResultnameBox{v: v}
}
