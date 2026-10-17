// Package ext declares an interface whose method takes a context and returns
// no error, so an implementation in package a cannot return one.
package ext

import "context"

// Runner runs best-effort work.
type Runner interface {
	Run(ctx context.Context)
}
