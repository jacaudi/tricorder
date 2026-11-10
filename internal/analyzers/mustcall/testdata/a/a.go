package a

import (
	"embed"
	htmltemplate "html/template"
	"net/netip"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/google/uuid"
)

//go:embed tmpl
var files embed.FS

//go:embed tmpl/page.tmpl
var page string

var (
	//go:embed tmpl/page.tmpl
	grouped string
)

// pattern is a package-level variable that main or flag parsing may set
// after initialization, so it is not fixed.
var pattern = "a+"

const word = `^\w+$`

func MustParse(s string) int { return len(s) }

func MustAt(t time.Time) int { return t.Second() }

func MustLoad() int { return 0 }

func upper(s string) string { return strings.ToUpper(s) }

func funcMap() template.FuncMap { return template.FuncMap{"upper": upper} }

// Runtime input.

func Handle(s string) int {
	return MustParse(s) // want `^MustParse\(s\) can panic at run time inside Handle; call the error-returning form and return the error \(Google style: Must functions\)$`
}

func NewID() uuid.UUID {
	return uuid.Must(uuid.NewV7()) // want `^uuid\.Must\(uuid\.NewV7\(\)\) can panic at run time inside NewID;`
}

func Stamp() int {
	return MustAt(time.Now()) // want `^MustAt\(time\.Now\(\)\) can panic at run time inside Stamp;`
}

func Variable() *regexp.Regexp {
	return regexp.MustCompile(pattern) // want `^regexp\.MustCompile\(pattern\) can panic at run time inside Variable;`
}

func Param(s string) *regexp.Regexp {
	return regexp.MustCompile(s) // want `^regexp\.MustCompile\(s\) can panic at run time inside Param;`
}

func NoInput() int {
	return MustLoad() // want `^MustLoad\(\) can panic at run time inside NoInput;`
}

type Result struct {
	n   int
	err error
}

func (r Result) Must() int { return r.n }

func (r Result) MustWith(s string) int { return r.n + len(s) }

// A method's receiver is an input too.
func Value(r Result) int {
	return r.Must() + r.MustWith("1") // want `^r\.Must\(\) can panic at run time inside Value;` `^r\.MustWith\("1"\) can panic at run time inside Value;`
}

func Reparse(t *template.Template) *template.Template {
	return template.Must(t.Parse(page)) // want `^template\.Must\(t\.Parse\(page\)\) can panic at run time inside Reparse;`
}

var funcs = template.FuncMap{"upper": upper}

func FuncsVar() *template.Template {
	return template.Must(template.New("x").Funcs(funcs).Parse(page)) // want `^… can panic at run time inside FuncsVar;`
}

func FuncsLiteral() *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"f": func() string { return "" }}).Parse(page)) // want `^… can panic at run time inside FuncsLiteral;`
}

func FuncsMethod(r Result) *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"must": r.Must}).Parse(page)) // want `^… can panic at run time inside FuncsMethod;`
}

func FuncsKey(k string) *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{k: upper}).Parse(page)) // want `^… can panic at run time inside FuncsKey;`
}

// File reads: a ParseFiles or ParseGlob call anywhere in a fixed chain reads
// files relative to the working directory, not input fixed at build time.

func ParseFiles() *template.Template {
	return template.Must(template.ParseFiles("a.html")) // want `^… reads files relative to the working directory inside ParseFiles; embed them with //go:embed and parse once with template\.ParseFS in a package-level var that callers only read or Execute, or call the error-returning form and return the error \(Google style: Must functions\)$`
}

func ParseGlob() *template.Template {
	return template.Must(template.New("x").ParseGlob("*.tmpl")) // want `^… reads files relative to the working directory inside ParseGlob;`
}

func HTMLParseFiles() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.ParseFiles("a.html", "b.html")) // want `^… reads files relative to the working directory inside HTMLParseFiles;`
}

func HTMLParseGlob() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.New("x").ParseGlob("*.html")) // want `^… reads files relative to the working directory inside HTMLParseGlob;`
}

// Each Must call gets its own class: the inner one parses a compiled-in
// template, the outer one's chain reads files.
func ParseThenGlob() *template.Template {
	return template.Must(template.Must(template.New("x").Parse(page)).ParseGlob("*.tmpl")) // want `^… reads files relative to the working directory inside ParseThenGlob;` `^… runs inside ParseThenGlob on input fixed at build time;`
}

// A file read deep in the receiver chain still reads files.
func CloneParsed() *template.Template {
	return template.Must(template.Must(template.ParseFiles("a.html")).Clone()) // want `^… reads files relative to the working directory inside CloneParsed;` `^… reads files relative to the working directory inside CloneParsed;`
}

// A file read on runtime input is runtime input.
func ParseFilesParam(name string) *template.Template {
	return template.Must(template.ParseFiles(name)) // want `^template\.Must\(template\.ParseFiles\(name\)\) can panic at run time inside ParseFilesParam;`
}

func ParseFilesReceiver(t *template.Template) *template.Template {
	return template.Must(t.ParseFiles("a")) // want `^template\.Must\(t\.ParseFiles\("a"\)\) can panic at run time inside ParseFilesReceiver;`
}

func ParseGlobFuncs() *template.Template {
	return template.Must(template.New("x").Funcs(funcMap()).ParseGlob("*.tmpl")) // want `^… can panic at run time inside ParseGlobFuncs;`
}

// Compiled-in templates: a text/template or html/template Must on input
// fixed at build time that reads no files.

func ParseFS() *template.Template {
	return template.Must(template.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside ParseFS on input fixed at build time; build it once in a package-level var that callers only read or Execute, so a bad input fails at startup and in go test \(Google style: Must functions\)$`
}

func HTMLParseFS() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside HTMLParseFS on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
}

func Chain() *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"upper": upper, "lower": strings.ToLower}).Parse(page)) // want `^… runs inside Chain on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
}

func HTMLChain() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.New("x").Funcs(htmltemplate.FuncMap{"upper": upper}).Parse("{{.}}")) // want `^… runs inside HTMLChain on input fixed at build time; build it once in a package-level var that callers only read or Execute,`
}

// Other Must* calls on fixed input: a user's own MustX, a method Must, and a
// non-template standard-library Must*, regexp's on a fixed pattern that is not
// a constant included.

func Constant() int {
	return MustParse("42") // want `^MustParse\("42"\) runs inside Constant on constant arguments; unless it reads files or the environment or Constant changes the result, build it once in a package-level var so a bad input fails at startup and in go test; otherwise call the error-returning form and return the error \(Google style: Must functions\)$`
}

func ConstantExpr() int {
	return MustParse(word + "x") // want `^MustParse\(word \+ "x"\) runs inside ConstantExpr on constant arguments;`
}

func Embedded() int {
	return MustParse(page) + MustParse(grouped) // want `^MustParse\(page\) runs inside Embedded on constant arguments;` `^MustParse\(grouped\) runs inside Embedded on constant arguments;`
}

// Code has a Must method; a constant receiver is fixed.
type Code string

func (c Code) Must(s string) int { return len(c) + len(s) }

func Method() int {
	return Code("a").Must("b") // want `^Code\("a"\)\.Must\("b"\) runs inside Method on constant arguments;`
}

func EmbeddedPattern() *regexp.Regexp {
	return regexp.MustCompile(page) // want `^regexp\.MustCompile\(page\) runs inside EmbeddedPattern on constant arguments;`
}

func Stdlib() netip.Addr {
	return netip.MustParseAddr("127.0.0.1") // want `^netip\.MustParseAddr\("127\.0\.0\.1"\) runs inside Stdlib on constant arguments;`
}

// Constant regexp patterns.

func Valid(s string) bool {
	return regexp.MustCompile(`^[a-z]+$`).MatchString(s) // want "^regexp\\.MustCompile\\(`\\^\\[a-z\\]\\+\\$`\\) compiles a constant pattern on every call to Valid; compile it once in a package-level var \\(Google style: Must functions\\)$"
}

func Compiles() {
	_ = regexp.MustCompilePOSIX(word)     // want `^regexp\.MustCompilePOSIX\(word\) compiles a constant pattern on every call to Compiles;`
	_, _ = regexp.Compile(word)           // want `^regexp\.Compile\(word\) compiles a constant pattern on every call to Compiles;`
	_, _ = regexp.CompilePOSIX(word + "") // want `^regexp\.CompilePOSIX\(word \+ ""\) compiles a constant pattern on every call to Compiles;`
}

// Enclosing functions.

type Server struct{}

func (*Server) Serve() int {
	return MustParse("1") // want `^MustParse\("1"\) runs inside Serve on constant arguments;`
}

func Later() func() int {
	return func() int {
		return MustParse("1") // want `^MustParse\("1"\) runs inside Later on constant arguments;`
	}
}

// main and init are allowed places only as package main's main and the
// package's init function.
func main() {
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside main on constant arguments;`
}

type T struct{}

func (T) init() {
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside init on constant arguments;`
}
