package p_test

import (
	"fixture/variants/p"
	"fixture/variants/r"
)

// xfake is an external-test double of p.Sink.
type xfake struct{}

func (xfake) Put(p.Item) error { return nil }

// xtaker is an external-test double of r.Taker: r imports p, so r is rebuilt
// against p [p.test] for this test package.
type xtaker struct{}

func (xtaker) Take(p.Item) {}

var _ r.Taker = xtaker{}
