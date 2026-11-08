package importalias

import "testing"

func TestUninformative(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"util", true},
		{"utils", true},
		{"common", true},
		{"misc", true},
		{"helper", true},
		{"helpers", true},
		{"lib", true},
		{"model", true},
		{"types", true},
		{"client", true},
		{"api", true},
		{"shared", true},
		{"v1", true},
		{"v2", true},
		{"v10", true},
		{"v", false},
		{"vx", false},
		{"V1", false},
		{"v1a", false},
		{"utility", false},
		{"url", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := uninformative(tt.name); got != tt.want {
				t.Errorf("uninformative(%q) = %t, want %t", tt.name, got, tt.want)
			}
		})
	}
}

func TestNameMatchesPath(t *testing.T) {
	tests := []struct {
		name, path string
		want       bool
	}{
		{"url", "net/url", true},
		{"strconv", "strconv", true},
		{"urlx", "net/url", false},
		{"rand", "math/rand/v2", true},
		{"v2", "math/rand/v2", true},
		{"rand2", "math/rand/v2", false},
		{"yaml", "gopkg.in/yaml.v3", true},
		{"yaml.v3", "gopkg.in/yaml.v3", true},
		{"yamlx", "gopkg.in/yaml.v3", false},
		{"chi", "github.com/go-chi/chi/v5", true},
		// cmd/go rejects a major-version element with a leading zero.
		{"dep", "example.com/dep/v02", false},
		{"v02", "example.com/dep/v02", true},
		{"thing", "example.com/go-thing", false},
		{"go-thing", "example.com/go-thing", true},
		{"v1", "example.com/api/v1", true},
		{"api", "example.com/api/v1", false},
		{"x", "v2", false},
		{"x", "x.v", false},
		{"x", "x.vx", false},
		{"truth", "a/dep/liar", false},
	}
	for _, tt := range tests {
		t.Run(tt.path+" "+tt.name, func(t *testing.T) {
			if got := nameMatchesPath(tt.name, tt.path); got != tt.want {
				t.Errorf("nameMatchesPath(%q, %q) = %t, want %t", tt.name, tt.path, got, tt.want)
			}
		})
	}
}
