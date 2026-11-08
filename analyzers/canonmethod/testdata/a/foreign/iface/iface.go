package iface

import "context"

// Closer is an exported interface another package implements.
type Closer interface {
	Close(ctx context.Context) error // want `^Close has a canonical method name but signature func\(ctx context\.Context\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`
	String(n int) string             // want `^String has a canonical method name but signature func\(n int\) string; use the signature func\(\) string or another name \(Effective Go: interface names\)$`
}

// Reader is a generic exported interface.
type Reader[T any] interface {
	Read() T // want `^Read has a canonical method name but signature func\(\) T; use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`
}

// Printer is an exported interface another package implements.
type Printer interface {
	ToString() string // want `^ToString has a canonical method name but signature func\(\) string; use the signature String\(\) string or another name \(Effective Go: interface names\)$`
}
