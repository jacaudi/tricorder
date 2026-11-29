package main

import (
	"regexp"
	"text/template"

	"a"
)

// A package main reads its files at startup, which is its place to fail.
var mainTmpl = template.Must(template.ParseFiles("page.tmpl"))

func main() {
	_ = mainTmpl
	_ = a.MustParse("1")
	_ = regexp.MustCompile("x+")
	func() { _ = a.MustParse("2") }()
	run("y")
}

// run is reported even though only main calls it: a known false positive
// (design §6.5).
func run(s string) {
	_ = a.MustParse(s)           // want `^a\.MustParse\(s\) can panic at run time inside run;`
	_ = regexp.MustCompile("y+") // want `^regexp\.MustCompile\("y\+"\) compiles a constant pattern on every call to run;`
}
