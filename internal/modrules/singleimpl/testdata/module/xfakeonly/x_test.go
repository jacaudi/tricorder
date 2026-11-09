package xfakeonly_test

import "fixture/singleimpl/xfakeonly"

type fake struct{}

func (fake) DoXfakeonly() {}

var _ xfakeonly.Port = fake{}
