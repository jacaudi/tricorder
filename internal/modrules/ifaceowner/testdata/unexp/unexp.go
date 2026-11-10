// Package unexp has an exported interface beside two implementations, returned only by an unexported function.
package unexp

// Walker is declared beside walker and other and returned by newWalker alone, so
// it is outside the exported API and used inside the package only.
type Walker interface{ WalkUnexp() }

type walker struct{}

func (walker) WalkUnexp() {}

type other struct{}

func (other) WalkUnexp() {}

func newWalker(file bool) Walker {
	if file {
		return other{}
	}
	return walker{}
}

// Use keeps newWalker used.
func Use() { newWalker(true).WalkUnexp() }
