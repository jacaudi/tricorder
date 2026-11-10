package foreign

import (
	"context"

	"a/foreign/iface"
)

type impl struct{}

// Close satisfies iface.Closer, so its signature is not impl's to choose.
func (impl) Close(ctx context.Context) error { return nil }

func (*impl) String(n int) string { return "" }

var _ iface.Closer = &impl{}

type other struct{}

// A same-named method with another signature is not fixed by the interface.
func (other) Close(ctx context.Context, force bool) error { return nil } // want `^Close has a canonical method name but signature func\(ctx context\.Context, force bool\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// A function, not a method, is never fixed by an interface.
func Close(ctx context.Context) error { return nil }

// An interface that repeats a method of an imported one is fixed there.
type mirror interface {
	Close(ctx context.Context) error
}

// An interface embedding the imported one declares no method of its own to judge.
type embedder interface {
	iface.Closer
	Other() int
}

// A concrete type satisfies an imported generic interface instantiated with int.
type intImpl struct{}

func (intImpl) Read() int { return 0 }

var _ iface.Reader[int] = intImpl{}

// A result the instantiation cannot bind is not the interface's signature.
type badImpl struct{}

func (badImpl) Read() (int, string) { return 0, "" } // want `^Read has a canonical method name but signature func\(\) \(int, string\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

// A type of another package is qualified by its import path, as go/types writes it relative to the package.
func (other) Flush(c iface.Closer) {} // want `^Flush has a canonical method name but signature func\(c a/foreign/iface\.Closer\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// ToString satisfies iface.Printer, so its name is not printer's to choose.
type printer struct{}

func (printer) ToString() string { return "" }

var _ iface.Printer = printer{}
