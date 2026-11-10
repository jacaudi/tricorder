package cmpor

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCmpor(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), Analyzer, "./...")
}

func TestCmporBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), Analyzer, "./...")
}
