package baseline

// Password is a hard-coded secret.
var Password = "hunter2hunter2"

// Plain is not a secret: no finding.
var Plain = "hello world"

// Check compares a token with the empty string: no finding.
func Check(token string) bool {
	return token == ""
}
