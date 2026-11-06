package a

// Test files are checked. The known false positive (addendum §5.9): a literal
// aliased so values passed as a []struct{…} parameter take the short name.
type pb = struct { // want `^type pb = struct\{status int; body string\} is an alias; declare a defined type,`
	status int
	body   string
}

func send(cases []struct {
	status int
	body   string
}) int {
	return len(cases)
}

var _ = send([]pb{{status: 200, body: "ok"}})
