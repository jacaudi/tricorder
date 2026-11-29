package pathident

import "testing"

func TestIsMajorVersion(t *testing.T) {
	tests := []struct {
		elem string
		want bool
	}{
		{"v2", true},
		{"v3", true},
		{"v10", true},
		{"v20", true},
		{"v100", true},
		{"v1", false},
		{"v0", false},
		{"v02", false},
		{"v00", false},
		{"v010", false},
		{"v", false},
		{"", false},
		{"vx", false},
		{"v2a", false},
		{"v2.0", false},
		{"v+2", false},
		{"v-2", false},
		{"V2", false},
		{"2", false},
		{"yaml.v3", false},
	}
	for _, tt := range tests {
		t.Run(tt.elem, func(t *testing.T) {
			if got := IsMajorVersion(tt.elem); got != tt.want {
				t.Errorf("IsMajorVersion(%q) = %t, want %t", tt.elem, got, tt.want)
			}
		})
	}
}

func TestUnreleased(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"example.com/m/cmd/tool", false},
		{"example.com/m/examples/demo", true},
		{"example.com/m/tools/gen", true},
		{"example.com/m/hack/x", true},
		{"example.com/m/internal/gen/x", true},
		{"example.com/tools/m/cmd/tool", true}, // the module path counts too
		{"example.com/m/internalx/tool", false},
		{"example.com/m/example/tool", false},
	}
	for _, tt := range tests {
		if got := Unreleased(tt.path); got != tt.want {
			t.Errorf("Unreleased(%q) = %t, want %t", tt.path, got, tt.want)
		}
	}
}
