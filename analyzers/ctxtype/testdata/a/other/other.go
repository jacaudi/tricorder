// Package other declares custom context types used from package a.
package other

import "context"

// Context is a struct custom context, used as a parameter from package a.
type Context struct {
	context.Context
}

// Iface is reported here, in the package that declares it.
type Iface interface { // want `interface Iface includes context.Context;`
	context.Context
}
