// Package s declares one interface per signature shape that a signature
// string would get wrong.
package s

// Names has named parameters and results.
type Names interface {
	Do(ctx string, n int) (out string, err error)
}

// unnamed implements Names with unnamed parameters and results.
type unnamed struct{}

func (unnamed) Do(string, int) (string, error) { return "", nil }

// Anys is written with interface{}.
type Anys interface {
	Take(x interface{}) interface{}
}

// anyImpl implements Anys, written with any.
type anyImpl struct{}

func (anyImpl) Take(x any) any { return x }

// Bytes is written with byte and []byte.
type Bytes interface {
	Sum(b []byte) uint8
}

// uint8Impl implements Bytes, written with uint8 and []uint8.
type uint8Impl struct{}

func (uint8Impl) Sum(b []uint8) byte { return 0 }

// Promoted has a method with named results.
type Promoted interface {
	Fetch() (data []byte, err error)
}

// base declares Fetch with named results.
type base struct{}

func (base) Fetch() (data []byte, err error) { return nil, nil }

// wrapper gets Fetch promoted from base.
type wrapper struct{ base }
