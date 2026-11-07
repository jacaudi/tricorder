package fixture

// RawstringQuoted escapes its quotes; rawstring wants a raw string literal.
const RawstringQuoted = "say \"hello\""

// RawstringUsage is joined from \n-terminated literals; rawstring wants one
// raw string literal.
const RawstringUsage = "usage: tool\n" +
	"  -h help\n"
