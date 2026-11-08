package f

import "f/dep"

var _ dep.Exported = T{}

// Minor declares Mine, the signature a concrete method may not change.
type Minor interface {
	Mine(n int) // want `^not fixed$`
}

// Mirror repeats a method of an imported interface, so its name is fixed there.
type Mirror interface {
	Match(n int) error // want `^fixed$`
}

type T struct{}

func (T) Match(n int) error { return nil } // want `^fixed$`

func (T) Mine(n int) {} // want `^fixed$`

func (T) Free() {} // want `^not fixed$`

type U struct{}

// A same-named method with another signature is fixed by neither interface.
func (U) Mine(n int64) {} // want `^not fixed$`

func (U) Match(n int64) error { return nil } // want `^not fixed$`

func Match(n int) error { return nil } // want `^not fixed$`

func Mine(n int) {} // want `^not fixed$`
