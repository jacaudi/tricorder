// Package fieldiface reports an exported field of an exported struct type
// whose type is an unexported interface of the same package (go-standards
// §12 carve-out, §1). The field is API, so its interface is too: another
// package cannot name an unexported type, and go doc cannot show it.
// golangci-lint's iface unexported reports the same form in function and
// method signatures only.
//
// The field's type is looked through parentheses, *, [], [n], map values, chan
// and generic instantiation (the generic type itself, not its type arguments),
// as iface unexported does for parameters. An unexported alias of another
// package's interface (type writer = io.Writer) is reported too; there, name
// that interface in the field instead of exporting the alias. error, any,
// type parameters, embedded fields, unexported fields, unexported structs and
// package main are not reported (nothing can import package main, so
// "exported" says nothing there), and generated and _test.go files are skipped.
//
// Known false positive (D153): a deliberately sealed or reflection-special
// interface, as go-tpm's tpm2 handle is. Suppress it with
// //nolint:tricorder // fieldiface: <why>.
//
// Known misses: an unexported interface inside a func-typed field's signature
// (Hook func(jar)), and an exported package-level var of an unexported
// interface type. Also missed: an unexported interface used as a type argument
// (List[jar], atomic.Pointer[jar]), an anonymous struct behind a wrapper
// ([]struct{ Jar jar }), and exported fields of an unexported struct that
// other packages reach through an alias, a defined type or embedding.
package fieldiface
