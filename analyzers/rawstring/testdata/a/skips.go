package a

import "fmt"

// Plain has no escape at all.
const Plain = "say hello"

// Raw is already a raw string.
const Raw = `say "hello"`

// Newline has an escape that is neither \" nor \\.
const Newline = "say \"hello\"\n"

// Tab has an escape that is neither \" nor \\.
const Tab = "C:\\temp\t\"file\""

// Hex has an escape that is neither \" nor \\.
const Hex = "a\x41 \"b\""

// Unicode has an escape that is neither \" nor \\.
const Unicode = "\u00e9 \"b\""

// Ticked holds a character a raw string cannot.
const Ticked = "run `go test` \"now\""

// Opened is a printf operand wrapped in escaped quotes; printfstyle owns it.
var Opened = fmt.Errorf("open \"%s\": %w", "x", fmt.Errorf("y"))

// WholeVerb is a wholly quoted verb.
var WholeVerb = fmt.Sprintf("\"%s\"", "x")

// Items puts the verb right after the escaped quote.
var Items = fmt.Sprintf("\"%d items\"", 3)

// tagged has a struct tag written as an interpreted string.
type tagged struct {
	Name string "json:\"name\""
	Path string "json:\"path\" yaml:\"path\""
}

var _ = tagged{}

// Single has one \n-terminated literal and no chain.
const Single = "usage\n"
