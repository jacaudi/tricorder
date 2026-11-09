package modrules

import "github.com/jacaudi/tricorder/internal/modcheck"

// All returns the module-wide rules in name order. cmd/tricorder-module runs
// them, and RULES.md's tm-table is rendered from them.
func All() []modcheck.Rule {
	return nil
}
