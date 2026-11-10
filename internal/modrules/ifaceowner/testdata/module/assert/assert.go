// Package assert has an interface with a compile-time assertion for each of its two implementations.
package assert

// Port is declared beside one and two, which assert it.
type Port interface{ DoAssert() }

type one struct{}

func (*one) DoAssert() {}

type two struct{}

func (*two) DoAssert() {}

var (
	_ Port = (*one)(nil)
	_ Port = (*two)(nil)
)

// New returns an implementation as the interface.
func New() Port { return &one{} }
