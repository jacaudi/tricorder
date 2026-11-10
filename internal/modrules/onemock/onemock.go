package onemock

import (
	"cmp"
	"fmt"
	"go/token"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the onemock rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "onemock",
		Doc: `reports every import of a mock library in a module that imports two or more distinct mock libraries

Personal Go standards §8.4: "If a mock library is needed for complex
interaction verification, standardize on one per project. Do not mix mock
libraries in the same codebase."

The mock libraries are, by exact import path: github.com/golang/mock/gomock,
go.uber.org/mock/gomock, github.com/stretchr/testify/mock,
github.com/vektra/mockery, github.com/gojuno/minimock/v3,
github.com/petergtz/pegomock/v4 and github.com/matryer/moq. Files are every
file of the module, test files, external test packages and generated files
included: a generated mock (mockgen, mockery, minimock) is a use of its
library.

Reported at each import spec of a mock library, when the module imports two or
more distinct ones, naming the other libraries (sorted); the first import
(file, line, column order) of each other library is a related location, so the
message does not grow with the module. A finding in a generated file is
dropped, as every rule's is, but its import still counts toward the libraries
and is a related location.

Not reported: a module that imports one mock library, however many times; any
other package of a mock project (testify/assert, testify/require, mockgen).

Not enforced: §8.4's "prefer a hand-written fake over a mock-generation
library", which needs judgement of "complex interaction verification" and is
not static.

Known false positives: a module in the middle of a deliberate migration from
one library to another. Suppress with //tricorder:ignore onemock // <why>.

Known misses: a library not in the list; a mock library imported only through
a build tag that --tags does not select.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	byLib := imports(m)
	if len(byLib) < 2 {
		return nil
	}
	var findings []modcheck.Finding
	libs := slices.Sorted(maps.Keys(byLib))
	for _, lib := range libs {
		var others []string
		var related []modcheck.Related
		for _, o := range libs {
			if o != lib {
				others = append(others, o)
				related = append(related, modcheck.Related{Pos: byLib[o][0], Message: "imports " + o})
			}
		}
		for _, pos := range byLib[lib] {
			findings = append(findings, modcheck.Finding{
				Pos: pos,
				Message: fmt.Sprintf("%s mixes mock libraries in the module (also %s); standardize on one (go-standards §8.4)",
					lib, strings.Join(others, ", ")),
				Related: related,
			})
		}
	}
	return findings
}

// isMockLibrary reports whether path is the import path of a mock library
// go-standards §8.4 names.
func isMockLibrary(path string) bool {
	return slices.Contains([]string{
		"github.com/gojuno/minimock/v3",
		"github.com/golang/mock/gomock",
		"github.com/matryer/moq",
		"github.com/petergtz/pegomock/v4",
		"github.com/stretchr/testify/mock",
		"github.com/vektra/mockery",
		"go.uber.org/mock/gomock",
	}, path)
}

// imports returns the position of each import spec of a mock library, by
// library path and in position order. A spec that a package and its test
// variant both type-check appears twice; Report keeps one of the identical
// findings.
func imports(m *modcheck.Module) map[string][]token.Position {
	byLib := map[string][]token.Position{}
	for _, pkg := range m.Pkgs {
		for _, f := range pkg.Syntax {
			for _, s := range f.Imports {
				path, err := strconv.Unquote(s.Path.Value)
				if err != nil || !isMockLibrary(path) {
					continue
				}
				byLib[path] = append(byLib[path], m.Fset.Position(s.Pos()))
			}
		}
	}
	for _, specs := range byLib {
		slices.SortFunc(specs, func(a, b token.Position) int {
			return cmp.Or(cmp.Compare(a.Filename, b.Filename), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
		})
	}
	return byLib
}
