package a

import (
	"regexp"
	"text/template"
)

// The allowed places: init, a Must* function or method, and a function
// literal in a package-level var initializer, which has no enclosing
// function declaration.

func init() {
	_ = MustParse("1")
	_ = regexp.MustCompile("x+")
	func() { _ = MustParse(pattern) }()
}

func MustCompileAll() []*regexp.Regexp {
	return []*regexp.Regexp{regexp.MustCompile("a"), regexp.MustCompile(pattern)}
}

func mustTemplate() *template.Template {
	return template.Must(template.New("x").Parse(page))
}

func (T) MustGet() int { return MustParse("1") }

var compiled = regexp.MustCompile("b+")

var lazy = func() int { return MustParse("1") }

var built = func() *template.Template {
	return template.Must(template.New("x").Parse(page))
}()

// Not a Must call, nor a constant regexp compile.

func Mustard() int { return 0 }

func mustang() int { return 0 }

func NotMust(s string) (*regexp.Regexp, error) {
	_ = Mustard() + mustang()
	mustLocal := func(string) int { return 0 }
	_ = mustLocal("1")
	_ = regexp.QuoteMeta("a.b")
	_, _ = regexp.MatchString("a+", s)
	return regexp.Compile(s)
}
