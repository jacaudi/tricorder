package a

// A prefix followed by a lowercase letter, or a suffix after a capital.

type Mockingbird struct{}

type Stubborn struct{}

type Spyglass struct{}

type HTTPMock struct{}

// Interfaces.

type FakeStorer interface{ Get() string }

// An alias of an interface is an interface too, and is skipped.
type MockStorer = FakeStorer

// Runner is a fake runner, as an interface.
type Runner interface{ Run() }

// Unexported types.

type fakeStore struct{}

// A doc comment that mentions a double without defining the type as one.

// Clock reads the time; tests inject a fake.
type Clock struct{}

// Thing is a fakeable thing.
type Thing struct{}

// Pool is a real pool, not a fake.
type Pool struct{}

// Lister is the fake lister.
type Lister struct{}

// Fake is a fake.
type Other struct{}

// A type declared in a function.
func local() any {
	type FakeLocal struct{}
	return FakeLocal{}
}

var _ = []any{fakeStore{}, local}
