// Package unused has exported interfaces that no code references.
package unused

// Store is not referenced at all.
type Store interface{ Get() string }

// Tree names itself in its own declaration and nowhere else.
type Tree interface{ Child() Tree }
