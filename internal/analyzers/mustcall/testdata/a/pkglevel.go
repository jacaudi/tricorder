package a

import (
	"fmt"
	htmltemplate "html/template"
	"regexp"
	"text/template"
)

// Package-level Must* inputs that read files at package initialization
// (D8), and their controls.

var filesTmpl = template.Must(template.ParseGlob("*")) // want `^template\.Must\(template\.ParseGlob\("\*"\)\) reads files relative to the working directory at package initialization; embed them with //go:embed and parse them with template\.ParseFS \(go-standards §5\.4\)$`

var (
	globTmpl = template.Must(template.New("x").ParseGlob("*"))                // want `^… reads files relative`
	htmlTmpl = htmltemplate.Must(htmltemplate.ParseGlob("*"))                 // want `^… reads files relative`
	nested   = []any{template.Must(template.ParseGlob("*"))}                  // want `^template\.Must\(template\.ParseGlob\("\*"\)\) reads files`
	long     = template.Must(template.ParseFiles("tmpl/page.tmpl", "a.tmpl")) // want `^… reads files`
)

// Controls: embedded files, a parsed constant, a regexp, runtime input, a call
// that is not Must*, and
// a function literal that runs only when called.
var (
	fsTmpl      = template.Must(template.ParseFS(files, "tmpl/*.tmpl"))
	constTmpl   = template.Must(template.New("x").Parse(page))
	pkgRegexp   = regexp.MustCompile(word)
	runtimeTmpl = template.Must(template.ParseFiles(pattern))
	laterTmpl   = func() *template.Template { return template.Must(template.ParseFiles("a.tmpl")) }
	printed     = fmt.Sprint(template.ParseGlob("*"))
	_           = template.Must(template.ParseFiles("a.tmpl")) // want `^… reads files relative to the working directory at package initialization;`
)
