// Package nocopy reports a copy of an existing value whose methods use a
// pointer receiver: bytes.Buffer, bytes.Reader, strings.Builder,
// strings.Reader, bufio.Reader, bufio.Writer, bufio.Scanner and
// hash/maphash.Hash, and the structs and arrays holding one by value (Go code
// review comments: copying; D182; Phase 5 design §7.4).
//
// Types holding a sync.Locker or noCopy are skipped: govet's copylocks
// reports them.
package nocopy
