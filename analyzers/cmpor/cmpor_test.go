package cmpor_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cmpor"
)

func TestCmpor(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), cmpor.Analyzer, "./...")
}

func TestCmporBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), cmpor.Analyzer, "./...")
}
