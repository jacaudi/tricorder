package a

// Named as a double: a prefix followed by the end of the name, a capital, a
// digit or an underscore.

type FakeStore struct{} // want `^exported FakeStore is a test double in a production package; move it to package atest, or to a _test\.go file if only this package's tests use it \(Google best practices: test doubles\)$`

type Mock struct{} // want `^exported Mock is a test double`

type StubClock struct{} // want `^exported StubClock is a test double`

type Spy2 struct{} // want `^exported Spy2 is a test double`

type Dummy_Writer struct{} // want `^exported Dummy_Writer is a test double`

type FakeÉtat struct{} // want `^exported FakeÉtat is a test double`

// Named as a double: a suffix after a lowercase letter or a digit.

type StoreFake struct{} // want `^exported StoreFake is a test double`

type StoreFakes struct{} // want `^exported StoreFakes is a test double`

type StoreMock struct{} // want `^exported StoreMock is a test double`

type StoreMocks struct{} // want `^exported StoreMocks is a test double`

type ClockStub struct{} // want `^exported ClockStub is a test double`

type ClockStubs struct{} // want `^exported ClockStubs is a test double`

type WriterSpy struct{} // want `^exported WriterSpy is a test double`

type WriterSpies struct{} // want `^exported WriterSpies is a test double`

type ConnDummy struct{} // want `^exported ConnDummy is a test double`

type ConnDummies struct{} // want `^exported ConnDummies is a test double`

type Store2Fake struct{} // want `^exported Store2Fake is a test double`

// Any kind of type but an interface, generic and alias types included.

type FakeID string // want `^exported FakeID is a test double`

type FakeCache[K comparable] struct{ m map[K]string } // want `^exported FakeCache is a test double`

type MockStore = FakeStore // want `^exported MockStore is a test double`

// Defined as a double by the first sentence of its doc comment.

// Recorder is a fake recorder that keeps every call in memory.
type Recorder struct{} // want `^exported Recorder is a test double`

// Sender is a test double for the mail sender.
type Sender struct{} // want `^exported Sender is a test double`

// Printer IS A MOCK printer.
type Printer struct{} // want `^exported Printer is a test double`

// Sink is a
// stub that discards what it is given.
type Sink struct{} // want `^exported Sink is a test double`

// Watcher is a spy.
type Watcher struct{} // want `^exported Watcher is a test double`

// Placeholder is a dummy value.
type Placeholder struct{} // want `^exported Placeholder is a test double`

// Option is an stub option, misspelled.
type Option struct{} // want `^exported Option is a test double`

type (
	// Pipe is a fake pipe.
	Pipe struct{} // want `^exported Pipe is a test double`
	// Real is a real type.
	Real struct{}
)

// Tap is a mock tap, documented on its one-spec group.
type (
	Tap struct{} // want `^exported Tap is a test double`
)

// The group's doc is each spec's when the spec has none, as go/doc reads it
// (reader.go readType): the doc defines Alpha as a double, and not Beta,
// because its first word is not Beta.

// Alpha is a fake alpha, documented on a group of two.
type (
	Alpha struct{} // want `^exported Alpha is a test double`
	Beta  struct{}
)
