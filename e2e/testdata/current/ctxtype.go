package fixture

import "context"

// ctxtypeRequest carries a user beside its context.
type ctxtypeRequest struct {
	context.Context
	User string
}

// ctxtypeServe takes a custom context; ctxtype wants a context.Context.
func ctxtypeServe(r *ctxtypeRequest) error { return r.Err() }
