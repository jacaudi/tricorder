package a

import (
	"context"
	"time"
)

// An interface that embeds context.Context.
type Context interface { // want `^interface Context includes context.Context; pass a context.Context and carry the extra values as explicit parameters \(Google style: custom contexts\)$`
	context.Context
	User() string
}

// An interface whose method set spells out context.Context's methods.
type spelled interface { // want `interface spelled includes context.Context;`
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
	Trace() string
}

// An interface that includes context.Context through another one.
type nested interface { // want `interface nested includes context.Context;`
	Context
}

// A generic interface.
type valued[T any] interface { // want `interface valued includes context.Context;`
	context.Context
	Get() T
}

// A constraint interface whose methods include context.Context's is
// reported as the design's text reads; a known false positive (plan
// ruling 31): no value has this type.
type intCtx interface { // want `interface intCtx includes context.Context;`
	~int
	context.Context
}

// A defined type over context.Context is not context.Context.
type defined context.Context // want `interface defined includes context.Context;`

// RequestContext is a struct type that implements context.Context by
// embedding; containedctx reports its declaration, ctxtype its uses.
type RequestContext struct {
	context.Context
	Name string
}

// ptrCtx implements context.Context on its pointer.
type ptrCtx struct{ parent context.Context }

func (p *ptrCtx) Deadline() (time.Time, bool) { return p.parent.Deadline() }
func (p *ptrCtx) Done() <-chan struct{}       { return p.parent.Done() }
func (p *ptrCtx) Err() error                  { return p.parent.Err() }
func (p *ptrCtx) Value(key any) any           { return p.parent.Value(key) }

// genCtx is a generic struct context.
type genCtx[T any] struct {
	context.Context
	v T
}

// ctxAlias names a custom context type through an alias.
type ctxAlias = RequestContext

func Handle(ctx Context) error { // want `^parameter ctx has the custom context type Context; take ctx context.Context instead \(Google style: custom contexts\)$`
	return ctx.Err()
}

func byValue(rc RequestContext) {} // want `parameter rc has the custom context type RequestContext;`

func byPointer(rc *RequestContext) {} // want `parameter rc has the custom context type \*RequestContext;`

func pointerMethods(c *ptrCtx) {} // want `parameter c has the custom context type \*ptrCtx;`

// The type or its pointer implements context.Context.
func valueOfPointerImpl(c ptrCtx) {} // want `parameter c has the custom context type ptrCtx;`

func instantiated(c *genCtx[int]) {} // want `parameter c has the custom context type \*genCtx\[int\];`

func throughAlias(c ctxAlias) {} // want `parameter c has the custom context type ctxAlias;`

func definedParam(c defined) {} // want `parameter c has the custom context type defined;`

// Each name of a parameter list is reported, after other parameters.
func both(n int, a, b Context) {} // want `parameter a has` `parameter b has`

// An unnamed or blank parameter has no name to print.
func unnamed(Context) {} // want `parameter _ has the custom context type Context;`

func blank(_ Context) {} // want `parameter _ has the custom context type Context;`

type server struct{}

// A method's parameters are checked; its receiver is not.
func (s *server) serve(ctx Context) {} // want `parameter ctx has the custom context type Context;`

// Function literals, at package level and inside functions.
var handler = func(ctx Context) {} // want `parameter ctx has the custom context type Context;`

func local() {
	type localCtx interface { // want `interface localCtx includes context.Context;`
		context.Context
	}
	_ = func(c localCtx) {} // want `parameter c has the custom context type localCtx;`
}
