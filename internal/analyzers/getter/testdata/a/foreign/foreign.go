package foreign

import "a/foreign/iface"

type impl struct{}

// GetStatus satisfies iface.Status, so its name is not impl's to choose.
func (impl) GetStatus() int { return 1 }

func (*impl) GetParam(n int) int { return n }

var _ iface.Status = &impl{}

type other struct{}

// A same-named method with another signature is not fixed by the interface.
func (other) GetStatus(n int) int { return n } // want `^GetStatus has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

type third struct{}

// A method no imported interface declares is reported.
func (third) GetState() int { return 1 } // want `^GetState has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// A function, not a method, is never fixed by an interface.
func GetStatus() int { return 1 } // want `^GetStatus has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// An interface that repeats a method of an imported one is fixed there.
type mirror interface {
	GetStatus() int
}

// An interface embedding the imported one declares no method of its own to judge.
type embedder interface {
	iface.Status
	Other() int
}

// A concrete type satisfies an imported generic interface instantiated with int.
type intImpl struct{}

func (intImpl) GetValue() int { return 0 }

var _ iface.Getter[int] = intImpl{}
