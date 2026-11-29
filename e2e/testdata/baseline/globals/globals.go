// Package globals plants Must*-initialized package vars (D6) and their
// controls.
package globals

import (
	"net/netip"
	"regexp"
	"text/template"
)

// A Must* initializer runs once at package initialization: not reported.
var tmpl = template.Must(template.New("x").Parse("{{.}}"))

var (
	grouped                = netip.MustParseAddr("192.0.2.1")
	typed   *regexp.Regexp = regexp.MustCompilePOSIX("a+")
)

// Controls: an unexported must helper, not a Must* call, and a name that
// only starts with must.
var lower = mustInt("1")

func mustInt(s string) int { return len(s) }

var notMust = template.New("x")

var mustard = mustardSeed()

func mustardSeed() int { return 0 }

var db = must(netip.ParseAddr("192.0.2.1"))

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Use reads every var.
func Use() (any, any, any, any, any, any, any) {
	return tmpl, grouped, typed, lower, notMust, mustard, db
}
