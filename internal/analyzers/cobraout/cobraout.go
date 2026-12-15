package cobraout

import (
	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports command handlers that bypass cmd.OutOrStdout() and
// cmd.ErrOrStderr(), and Execute calls on a root command that does not set
// SilenceUsage.
var Analyzer = &analysis.Analyzer{
	Name: "cobraout",
	Doc: `reports a cobra handler that writes to os.Stdout or os.Stderr, and a root command run without SilenceUsage

Cobra handler that writes to os.Stdout, os.Stderr, fmt.Print* or print; root
command executed without SilenceUsage: true

(go-standards §6, §6.3)`,
	URL: rulesurl.TR("cobraout"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	files := scope.Files(pass, false)
	checkWrites(pass, files)
	checkSilence(pass, files)
	return nil, nil
}
