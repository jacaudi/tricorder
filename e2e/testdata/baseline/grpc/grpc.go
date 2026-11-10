// Package grpc stands in for google.golang.org/grpc: forbidigo matches the package name.
package grpc

// DialOption is a stand-in dial option.
type DialOption struct{}

// WithInsecure is the plaintext dial option.
func WithInsecure() DialOption { return DialOption{} }
