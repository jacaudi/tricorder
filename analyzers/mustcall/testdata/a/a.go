package a

import (
	"embed"
	htmltemplate "html/template"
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

// Fixed input.

func Constant() int {
	return MustParse("42") // want `^MustParse\("42"\) runs inside Constant on input fixed at build time; build it once in a package-level var so a bad input fails at startup and in go test \(Google style: Must functions\)$`
}

func ConstantExpr() int {
	return MustParse(word + "x") // want `^MustParse\(word \+ "x"\) runs inside ConstantExpr on input fixed at build time;`
}

func Embedded() int {
	return MustParse(page) + MustParse(grouped) // want `^MustParse\(page\) runs inside Embedded on input fixed` `^MustParse\(grouped\) runs inside Embedded on input fixed`
}

func ParseFS() *template.Template {
	return template.Must(template.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside ParseFS on input fixed at build time;`
}

func HTMLParseFS() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.ParseFS(files, "tmpl/*.tmpl")) // want `^… runs inside HTMLParseFS on input fixed at build time;`
}

func Chain() *template.Template {
	return template.Must(template.New("x").Funcs(template.FuncMap{"upper": upper, "lower": strings.ToLower}).Parse(page)) // want `^… runs inside Chain on input fixed at build time;`
}

func HTMLChain() *htmltemplate.Template {
	return htmltemplate.Must(htmltemplate.New("x").Funcs(htmltemplate.FuncMap{"upper": upper}).Parse("{{.}}")) // want `^… runs inside HTMLChain on input fixed at build time;`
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
	return MustParse("1") // want `^MustParse\("1"\) runs inside Serve on input fixed`
}

func Later() func() int {
	return func() int {
		return MustParse("1") // want `^MustParse\("1"\) runs inside Later on input fixed`
	}
}

// main and init are allowed places only as package main's main and the
// package's init function.
func main() {
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside main on input fixed`
}

type T struct{}

func (T) init() {
	_ = MustParse("1") // want `^MustParse\("1"\) runs inside init on input fixed`
}
