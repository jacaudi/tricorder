package modrules

import (
	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules/cmdlayout"
	"github.com/jacaudi/tricorder/internal/modrules/examplelayout"
	"github.com/jacaudi/tricorder/internal/modrules/geninst"
	"github.com/jacaudi/tricorder/internal/modrules/ifaceowner"
	"github.com/jacaudi/tricorder/internal/modrules/localiface"
	"github.com/jacaudi/tricorder/internal/modrules/modalias"
	"github.com/jacaudi/tricorder/internal/modrules/onemock"
	"github.com/jacaudi/tricorder/internal/modrules/pkgdir"
	"github.com/jacaudi/tricorder/internal/modrules/pkgname"
	"github.com/jacaudi/tricorder/internal/modrules/singleimpl"
)

// All returns the module-wide rules in name order. cmd/tricorder-module runs
// them, and RULES.md's tm-table is rendered from them.
func All() []modcheck.Rule {
	return []modcheck.Rule{
		cmdlayout.New(),
		examplelayout.New(),
		geninst.New(),
		ifaceowner.New(),
		localiface.New(),
		modalias.New(),
		onemock.New(),
		pkgdir.New(),
		pkgname.New(),
		singleimpl.New(),
	}
}
