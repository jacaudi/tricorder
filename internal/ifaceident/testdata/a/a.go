package a

import "a/dep"

var _ dep.Exported = T{}

// here is an unexported interface of this package.
type here interface{ Here(n int) }

type T struct{}

func (T) Match(n int) error { return nil } // want `^foreign, not local$`

func (T) Inner(s string) {} // want `^foreign, not local$`

func (T) Deep() {} // want `^foreign, not local$`

func (T) Hidden() {} // want `^not foreign, not local$`

func (T) Lonely() {} // want `^not foreign, not local$`

func (T) Plain() {} // want `^not foreign, not local$`

func (*T) Other() {} // want `^not foreign, not local$`

func (T) Here(n int) {} // want `^not foreign, local$`

type U struct{}

func (U) Match(n int64) error { return nil } // want `^not foreign, not local$`

func (U) Inner(s string) error { return nil } // want `^not foreign, not local$`

func (U) Here(n int64) {} // want `^not foreign, not local$`

func Match(n int) error { return nil } // want `^not foreign, not local$`

func Here(n int) {} // want `^not foreign, not local$`
