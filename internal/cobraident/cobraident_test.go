package cobraident

import (
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportHandlers reports the opening brace of every body Handlers returns,
// so analysistest can check the resolution and the deduplication.
var reportHandlers = &analysis.Analyzer{
	Name: "reporthandlers",
	Doc:  "reports every handler body cobraident.Handlers finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, body := range Handlers(pass, pass.Files) {
			pass.Reportf(body.Lbrace, "handler")
		}
		return nil, nil
	},
}

func TestHandlers(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), reportHandlers, "a")
}

func TestIsHandlerField(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "Run", want: true},
		{name: "RunE", want: true},
		{name: "PreRun", want: true},
		{name: "PreRunE", want: true},
		{name: "PostRun", want: true},
		{name: "PostRunE", want: true},
		{name: "PersistentPreRun", want: true},
		{name: "PersistentPreRunE", want: true},
		{name: "PersistentPostRun", want: true},
		{name: "PersistentPostRunE", want: true},
		{name: "ValidArgsFunction", want: false},
		{name: "Use", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsHandlerField(tt.name); got != tt.want {
				t.Errorf("IsHandlerField(%q) = %t, want %t", tt.name, got, tt.want)
			}
		})
	}
}
