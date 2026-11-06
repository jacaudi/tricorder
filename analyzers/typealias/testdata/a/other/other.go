// Package other declares types that package a aliases from outside.
package other

// Thing is a type of another package.
type Thing struct{ n int }

// Source is a generic interface of another package.
type Source[T any] interface{ Get() T }
