package p_test

import "fixture/variants/p"

// xfake is an external-test double of p.Sink.
type xfake struct{}

func (xfake) Put(p.Item) error { return nil }
