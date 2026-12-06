// Package core imports one package under each deny entry.
package core

import (
	"example.com/order/internal/cli"
	clisub "example.com/order/internal/cli/sub"
	"example.com/order/internal/engine/plugins"
	"example.com/order/internal/engine/zeta"
)

// Sum uses every import.
const Sum = cli.X + clisub.X + plugins.X + zeta.X
