package a

import "a/dep"

var _ dep.Exported = T{}

type T struct{}

func (T) Match(n int) error { return nil } // want `^foreign$`

func (T) Inner(s string) {} // want `^foreign$`

func (T) Deep() {} // want `^foreign$`

func (T) Hidden() {} // want `^not foreign$`

func (T) Lonely() {} // want `^not foreign$`

func (T) Plain() {} // want `^not foreign$`

func (*T) Other() {} // want `^not foreign$`

type U struct{}

func (U) Match(n int64) error { return nil } // want `^not foreign$`

func (U) Inner(s string) error { return nil } // want `^not foreign$`

func Match(n int) error { return nil } // want `^not foreign$`
