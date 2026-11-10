// Package insecure stands in for google.golang.org/grpc/credentials/insecure.
package insecure

// Credentials is a stand-in credentials type.
type Credentials struct{}

// NewCredentials returns plaintext transport credentials.
func NewCredentials() Credentials { return Credentials{} }
