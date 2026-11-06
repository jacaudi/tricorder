package fixture

import "fmt"

// ptrstringerID declares String on its pointer only.
type ptrstringerID struct{ n int }

// String prints the ID.
func (id *ptrstringerID) String() string { return fmt.Sprint(id.n) }

// ptrstringerPrint prints an ID value, so fmt never calls String;
// ptrstringer wants a pointer.
func ptrstringerPrint(id ptrstringerID) {
	fmt.Println(id)
}
