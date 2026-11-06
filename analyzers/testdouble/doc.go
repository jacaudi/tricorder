// Package testdouble reports an exported type, other than an interface,
// that a production package declares as a test double: its name starts with
// Fake, Mock, Stub, Spy or Dummy as a word (FakeStore, not Mockingbird) or
// ends with one (StoreFake), or its doc comment defines it as one ("Recorder
// is a fake …", not "tests inject a fake"). Shared doubles go in a <pkg>test
// package, others in a _test.go file (Google style: interfaces; Google best
// practices: test doubles; Phase 5c addendum §5.8).
//
// Only production files are checked, and a package whose name ends in test
// is skipped, which also skips one that merely ends so, such as latest.
//
// Known false positive (D153): an in-memory production implementation
// documented as "a fake …". Suppress it with
// //nolint:tricorder // testdouble: <why>.
package testdouble
