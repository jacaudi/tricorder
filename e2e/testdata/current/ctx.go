package fixture

import "context"

func handle(c context.Context) error { return c.Err() }

func suppressed(c context.Context) error { return c.Err() } //nolint:tricorder // ctxname: e2e proves tricorder-level suppression

func wrongName(c context.Context) error { return c.Err() } //nolint:ctxname // e2e proves a rule-level name does not suppress
