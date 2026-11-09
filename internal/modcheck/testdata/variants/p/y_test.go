package p_test

import (
	"fixture/variants/p"
	"fixture/variants/s"
)

// xtaker is an external-test double of r.Taker. The external test package
// reaches r only through s (p_test -> s -> r, and r imports p), so r and s are
// both rebuilt against p [p.test] and r is two imports away.
type xtaker struct{}

func (xtaker) Take(p.Item) {}

var _ s.Via = xtaker{}
