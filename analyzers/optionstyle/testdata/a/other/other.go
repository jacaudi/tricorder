package other

// Peer is a struct from another package.
type Peer struct{ Addr string }

// Option is an option type declared in this package; a.Remote returns it.
type Option func(*Peer)
