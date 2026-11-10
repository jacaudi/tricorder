// Package mutexfield reports a named struct field of type *sync.Mutex or
// *sync.RWMutex, where a value mutex's zero value is ready to use (Uber:
// zero-value mutexes are valid; Phase 5 design §7.7).
//
// Known false positive (design §7.7): a lock deliberately shared between
// structs. Suppress it with //nolint:tricorder // mutexfield: <why>.
package mutexfield
