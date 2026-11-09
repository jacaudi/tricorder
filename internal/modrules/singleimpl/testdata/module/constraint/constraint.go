// Package constraint has a constraint interface and a type that satisfies it.
package constraint

// Number has type terms, so it is a constraint, not an interface to report.
type Number interface {
	~int
	DoConstraint()
}

// MyInt satisfies Number.
type MyInt int

// DoConstraint satisfies Number.
func (MyInt) DoConstraint() {}
