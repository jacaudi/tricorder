package a

import (
	"testing"

	"a/ext"
)

const spaced = "named constant"

const joined = "joined" + " constant"

func TestConstantNames(t *testing.T) {
	t.Run("two words", func(t *testing.T) {})        // want `^subtest name "two words" contains a space; name subtests without spaces, slashes or non-printing characters \(Google style: subtest names\)$`
	t.Run("in/out", func(t *testing.T) {})           // want `^subtest name "in/out" contains a slash; name subtests without spaces, slashes or non-printing characters \(Google style: subtest names\)$`
	t.Run("tab\tname", func(t *testing.T) {})        // want `^subtest name "tab\\tname" contains a non-printing character; name subtests without spaces, slashes or non-printing characters \(Google style: subtest names\)$`
	t.Run("a b", func(t *testing.T) {})              // want `^subtest name "a\\u00a0b" contains a non-printing character;`
	t.Run("a b/c", func(t *testing.T) {})            // want `contains a space;`
	t.Run("a/b\tc", func(t *testing.T) {})           // want `contains a slash;`
	t.Run(spaced, func(t *testing.T) {})             // want `^subtest name "named constant" contains a space;`
	t.Run(joined, func(t *testing.T) {})             // want `^subtest name "joined constant" contains a space;`
	t.Run(("paren thesised"), func(t *testing.T) {}) // want `^subtest name "paren thesised" contains a space;`
	t.Run(`raw name`, func(t *testing.T) {})         // want `^subtest name "raw name" contains a space;`
}

func BenchmarkConstantName(b *testing.B) {
	b.Run("bench name", func(b *testing.B) {}) // want `^subtest name "bench name" contains a space;`
}

func TestAcceptedNames(t *testing.T) {
	t.Run("snake_case", func(t *testing.T) {})
	t.Run("kebab-case", func(t *testing.T) {})
	t.Run("dotted.name", func(t *testing.T) {})
	t.Run("héllo_wörld_世界", func(t *testing.T) {})
	t.Run("", func(t *testing.T) {})
}

type runner struct{}

func (runner) Run(name string, f func(*testing.T)) bool { return true }

func name() string { return "from a call" }

func TestSkipped(t *testing.T) {
	runner{}.Run("not a testing method", func(t *testing.T) {})
	t.Run(name(), func(t *testing.T) {})
	built := "variable " + "name"
	t.Run(built, func(t *testing.T) {})
	t.Run(t.Name(), func(t *testing.T) {})
}

const twice = "used twice"

func TestNamedConstantTwice(t *testing.T) {
	t.Run(twice, func(t *testing.T) {}) // want `^subtest name "used twice" contains a space;`
	t.Run(twice, func(t *testing.T) {})
}

func TestQualifiedConstantTwice(t *testing.T) {
	t.Run(ext.Name, func(t *testing.T) {}) // want `^subtest name "ext name" contains a space;`
	t.Run(ext.Name, func(t *testing.T) {})
}
