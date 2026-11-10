package a

// A generic receiver is a receiver like any other.
type box[T any] struct{ v T }

func (b box[T]) Read() T { return b.v } // want `^Read has a canonical method name but signature func\(\) T; use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

func (b *box[T]) Write(p []byte) (int, error) { return len(p), nil }

func (b *box[T]) String() string { return "" }

func (b box[T]) Close(v T) error { return nil } // want `^Close has a canonical method name but signature func\(v T\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// A method whose parameter is a type parameter is not Write's signature, even
// when the instantiation could be []byte.
type sinkOf[T ~[]byte] struct{}

func (sinkOf[T]) Write(p T) (int, error) { return len(p), nil } // want `^Write has a canonical method name but signature func\(p T\) \(int, error\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

// A generic interface fixes the signature of an implementer that binds its parameters.
type Source[T any] interface {
	Read(n int) T // want `^Read has a canonical method name but signature func\(n int\) T; use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`
}

type intSource struct{}

func (intSource) Read(n int) int { return 0 }

var _ Source[int] = intSource{}

type pair struct{}

func (pair) Read(n int) (int, string) { return 0, "" } // want `^Read has a canonical method name but signature func\(n int\) \(int, string\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

// A generic type with its own parameter binds the interface's.
type produced[T any] struct{ v T }

func (p produced[T]) Read(n int) T { return p.v }

var _ Source[string] = produced[string]{}
