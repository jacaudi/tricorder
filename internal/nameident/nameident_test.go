package nameident

import (
	"slices"
	"testing"
)

func TestWords(t *testing.T) {
	tests := []struct {
		name string
		give string
		want []string
	}{
		{"empty", "", nil},
		{"single-lower-letter", "a", []string{"a"}},
		{"single-upper-letter", "A", []string{"A"}},
		{"lower-word", "server", []string{"server"}},
		{"capitalized-word", "Server", []string{"Server"}},
		{"upper-run", "ABC", []string{"ABC"}},
		{"camel", "userName", []string{"user", "Name"}},
		{"initialism-last", "userID", []string{"user", "ID"}},
		{"initialism-first", "HTTPServer", []string{"HTTP", "Server"}},
		{"initialism-middle", "ServeHTTPNow", []string{"Serve", "HTTP", "Now"}},
		{"initialism-then-lower-run", "ServeHTTP", []string{"Serve", "HTTP"}},
		{"k-prefix", "kMaxSize", []string{"k", "Max", "Size"}},
		// Ruling: a plural initialism splits like any other run (userIDs: user, I, Ds);
		// a lower-case first letter before a capital run is its own word.
		{"plural-id", "userIDs", []string{"user", "I", "Ds"}},
		{"plural-initialism", "URLs", []string{"UR", "Ls"}},
		{"lower-first-initialism-ios", "iOSVersion", []string{"i", "OS", "Version"}},
		{"lower-first-initialism-grpc", "gRPCServer", []string{"g", "RPC", "Server"}},
		{"digit-then-upper", "s3Dest", []string{"s3", "Dest"}},
		{"digit-then-upper-at-end", "a1B", []string{"a1", "B"}},
		{"digit-then-upper-run", "s3DEST", []string{"s3", "DEST"}},
		{"digits-stay-with-word", "Int64Value", []string{"Int64", "Value"}},
		{"digit-after-upper-run", "HTTP2Server", []string{"HTTP2", "Server"}},
		{"digit-then-lower-continues", "x1y", []string{"x1y"}},
		{"leading-digit", "1Foo", []string{"1", "Foo"}},
		{"trailing-digit", "Foo2", []string{"Foo2"}},
		{"snake", "snake_case", []string{"snake", "case"}},
		{"all-caps-snake", "ALL_CAPS", []string{"ALL", "CAPS"}},
		{"leading-underscore", "_x", []string{"x"}},
		{"trailing-underscore", "x_", []string{"x"}},
		{"doubled-underscore", "a__b", []string{"a", "b"}},
		{"only-underscores", "__", nil},
		{"underscore-before-upper", "a_B", []string{"a", "B"}},
		{"non-ascii", "ÜberUser", []string{"Über", "User"}},
		{"non-ascii-upper-run", "ÉCOLEStart", []string{"ÉCOLE", "Start"}},
		// Ruling: the spelled rule splits at the P, as it does HTTPServer; no
		// special case for IPv4.
		{"mixed-case-initialism-ipv4", "IPv4Addr", []string{"I", "Pv4", "Addr"}},
		// Ruling: the same rule splits DDoS into D, Do, S; callers that look for
		// DDoS join adjacent words.
		{"mixed-case-initialism-ddos", "DDoSAttack", []string{"D", "Do", "S", "Attack"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Words(tt.give)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Words(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}
