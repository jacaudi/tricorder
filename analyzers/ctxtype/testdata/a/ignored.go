package a

import (
	"context"

	"a/other"
)

// context.Context, directly or through an alias, is what the rule asks for.
type stdCtx = context.Context

func plain(ctx context.Context) {}

func aliasOfStd(ctx stdCtx) {}

// Receivers are not parameters: up053/up053.go:20's shape.
func (r RequestContext) User() string { return r.Name }

func (r *RequestContext) rename(n string) { r.Name = n }

// An interface with only some of context.Context's methods.
type doner interface {
	Done() <-chan struct{}
	Err() error
}

func waits(d doner) {}

// A struct that holds a context in a named field does not implement
// context.Context (containedctx reports the field).
type holder struct{ ctx context.Context }

func holds(h holder) {}

// A type parameter constrained by a custom context.
func typeParam[C Context](c C) {}

// Types declared in other packages, as framework-forced signatures are.
func foreign(c *other.Context) {}

func foreignIface(c other.Iface) {}

// Only one pointer is removed.
func twice(c **RequestContext) {}

// A variadic or slice parameter's type is not a named type.
func many(cs ...Context) {}

func slice(cs []Context) {}

// Results are not parameters.
func makeCtx() Context { return nil }

// Interface methods and function types are not functions, methods or
// function literals.
type serveIface interface {
	Serve(c Context)
}

type handlerFunc func(c Context)

// An alias of an interface literal is not a named interface type.
type aliasIface = interface {
	context.Context
	X()
}

func aliased(c aliasIface) {}

// An interface with an empty type set implements every interface, but its
// methods do not include context.Context's.
type noTypes interface {
	int
	string
}
