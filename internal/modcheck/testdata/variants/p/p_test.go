package p

// fake is an in-package test double: it lives in the variant p [p.test].
type fake struct{}

func (fake) Put(Item) error { return nil }
