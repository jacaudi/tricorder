package xtestonly_test

import "fixture/single/xtestonly"

type fake struct{}

func (fake) DoXtest() {}

var _ xtestonly.Port = fake{}
