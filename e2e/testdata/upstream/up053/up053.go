// Package up053 shows custom context types.
package up053

import "context"

// Context is a request context carrying the user.
type Context interface { // UP-53: custom context interface type
	context.Context
	User() string
}

// RequestContext wraps a context with a user.
type RequestContext struct { // UP-53: custom context struct type
	context.Context

	Name string
}

// User returns the request user.
func (r RequestContext) User() string { return r.Name }

// Handle serves a request.
func Handle(ctx Context) error { // UP-53: custom context type in a signature
	if ctx.User() == "" {
		return ctx.Err()
	}
	return nil
}
