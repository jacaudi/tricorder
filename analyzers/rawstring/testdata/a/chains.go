package a

// Usage is multi-line help text.
const Usage = "usage: tool\n" + // want `multi-line constant is built from \\n-terminated literals; use a raw string literal \(Google best practices: constant strings\)`
	"  -h help\n"

// Three is a chain of three, reported once at the first literal.
const Three = "one\n" + // want `multi-line constant is built from \\n-terminated literals`
	"two\n" +
	"three\n"

// Grouped holds constants in a const block.
const (
	Head = "head\n" + // want `multi-line constant is built from \\n-terminated literals`
		"rule\n"
	Typed string = "typed\n" + // want `multi-line constant is built from \\n-terminated literals`
		"text\n"
	One = "one\n"
)

// Quotes escapes quotes inside a chain; reported once, as a chain.
const Quotes = "say \"a\"\n" + // want `multi-line constant is built from \\n-terminated literals`
	"say \"b\"\n"

// Parens wraps the chain.
const Parens = ("a\n" + // want `multi-line constant is built from \\n-terminated literals`
	"b\n")

func local() string {
	const text = "local\n" + // want `multi-line constant is built from \\n-terminated literals`
		"help\n"
	return text
}

// Escaped is a backslash then n, not a newline: two (a) reports, no chain.
const Escaped = "a\\n" + // want `string literal escapes quotes or backslashes`
	"b\\n" // want `string literal escapes quotes or backslashes`

// Name is a named constant.
const Name = "name"

// Open ends without a newline.
const Open = "first\n" + "second"

// Named has a non-literal in the chain.
const Named = "first\n" + Name + "second\n"

// RawPart has a raw literal in the chain.
const RawPart = "first\n" + `second\n`

// Backtick holds a character a raw string cannot.
const Backtick = "run `go test`\n" + "done\n"

// Var is not a constant.
var Var = "first\n" + "second\n"

func localVar() string {
	text := "local\n" + "help\n"
	return text
}

// Arg is a chain that is not a constant declaration.
func arg() string { return join("a\n" + "b\n") }

func join(s string) string { return s }

// Middle has one literal that does not end in a newline.
const Middle = "first\n" + "middle" + "last\n"

// Nul holds a character a raw string cannot.
const Nul = "a\x00\n" + "b\n"

// Invalid holds bytes that are not UTF-8, which a raw string cannot.
const Invalid = "\xff\n" + "b\n"

// Bom holds a byte order mark, which a raw string cannot.
const Bom = "\ufeff\n" + "b\n"

// HexNewline spells the newline as \x0a, not the \n escape.
const HexNewline = "first\x0a" + "second\x0a"

// Equal compares the literals; it is not a chain.
const Equal = "first\n" == "second\n"
