package a

import "context"

// Sink is a named interface; its method is reported once, here.
type Sink interface {
	Flush(ctx context.Context) error // want `^Flush has a canonical method name but signature func\(ctx context\.Context\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`
	Close() error
	Write(p []byte) (int, error)
	Other() int
}

// file implements Sink; its methods are not reported, the interface's are.
type file struct{}

func (file) Flush(ctx context.Context) error { return nil }

func (*file) Close() error { return nil }

func (file) Write(p []byte) (int, error) { return 0, nil }

func (file) Other() int { return 0 }

// A same-named method with another signature is fixed by nothing.
type loose struct{}

func (loose) Flush() int { return 0 } // want `^Flush has a canonical method name but signature func\(\) int; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// An unexported interface fixes its implementers too.
type quiet interface {
	Close(force bool) // want `^Close has a canonical method name but signature func\(force bool\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`
}

type quietImpl struct{}

func (quietImpl) Close(force bool) {}

// An interface alias and a local interface type are named declarations too.
type Alias = interface {
	String(prefix string) string // want `^String has a canonical method name but signature func\(prefix string\) string; use the signature func\(\) string or another name \(Effective Go: interface names\)$`
}

func local() {
	type scoped interface {
		ToString() string // want `^ToString has a canonical method name but signature func\(\) string; use the signature String\(\) string or another name \(Effective Go: interface names\)$`
	}
}

// A type constraint with methods is a named declaration.
type Number interface {
	~int
	Write(n int) // want `^Write has a canonical method name but signature func\(n int\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`
}

// An interface written inline is not a named declaration; nothing is checked.
func takes(x interface{ Close(n int) }) {}

type holder struct {
	c interface{ Read() int }
}

// Canonical interface methods are not reported.
type canon interface {
	Read(p []byte) (n int, err error)
	Write(p []byte) (n int, err error)
	Close() error
	Flush() error
	String() string
}

// Embedding: the method is reported once, where it is declared.
type inner interface {
	Close(n int) // want `^Close has a canonical method name but signature func\(n int\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`
}

type outer interface {
	inner
	Other() int
}

type viaOuter struct{}

func (viaOuter) Close(n int) {}

func (viaOuter) Other() int { return 0 }

// A struct embedding another carries its methods without declaring them.
type wrapper struct{ loose }

// A concrete method overrides one promoted from an embedded field: renaming it
// would still compile, through the promoted method, and skip the override.
type client struct{}

func (*client) Close(ctx context.Context) error { return nil } // want `^Close has a canonical method name but signature func\(ctx context\.Context\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

type cached struct{ *client }

func (c cached) Close(ctx context.Context) error { return c.client.Close(ctx) }

type cachedValue struct{ client }

func (cachedValue) Close(ctx context.Context) error { return nil }

// A method of the same name with another signature overrides nothing.
type renamed struct{ *client }

func (renamed) Close(ctx context.Context, n int) error { return nil } // want `^Close has a canonical method name but signature func\(ctx context\.Context, n int\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// A named field promotes nothing.
type holds struct{ c *client }

func (holds) Close(ctx context.Context) error { return nil } // want `^Close has a canonical method name but signature func\(ctx context\.Context\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// An interface fixes ToString like any other name: reported once, at the
// interface, and not at its implementer.
type Printer interface {
	ToString() string // want `^ToString has a canonical method name but signature func\(\) string; use the signature String\(\) string or another name \(Effective Go: interface names\)$`
}

type printed struct{}

func (printed) ToString() string { return "" }
