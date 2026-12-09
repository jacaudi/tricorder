package fixture

import "io"

type logger interface{ Log(msg string) }

// Proxy forwards connections and logs them.
type Proxy struct {
	Logger logger
	Audit  logger //nolint:tricorder // fieldiface: e2e proves suppression
	Out    io.Writer
}
