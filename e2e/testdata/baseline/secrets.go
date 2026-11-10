package baseline

// Password is a hard-coded secret.
var Password = "hunter2hunter2"

// Plain is not a secret: no finding.
var Plain = "hello world"

// EmptyToken is the absence of a secret: no finding.
var EmptyToken = ""

// Settings holds credentials.
type Settings struct {
	Password string
	Token    string
}

// Empty sets credentials to the empty string: no finding.
var Empty = Settings{Password: ""}

// Keys maps a credential key to an empty value: no finding.
var Keys = map[string]string{"auth.client_secret": ""}

// Check compares a token with the empty string: no finding.
func Check(token string) bool {
	return token == ""
}

// Accumulate starts a token accumulator at the empty string: no finding.
func Accumulate(parts []string) string {
	token := ""
	for _, p := range parts {
		token += p
	}
	return token
}

// Mixed holds a real secret beside an empty one: reported.
var Mixed = Settings{Password: "hunter2hunter2", Token: ""}

// MixedKeys holds a real key beside an empty one: reported.
var MixedKeys = map[string]string{"api_key": "AKIAIOSFODNN7EXAMPLE", "other_key": ""}
