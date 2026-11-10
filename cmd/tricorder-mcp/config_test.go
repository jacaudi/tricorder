package main

import "testing"

func TestParseAddr(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"unset-means-stdio", "", "", false},
		{"a-bare-port-gets-the-loopback-host", "8080", "127.0.0.1:8080", false},
		{"a-port-with-no-host-gets-the-loopback-host", ":8080", "127.0.0.1:8080", false},
		{"an-explicit-host-is-kept", "0.0.0.0:9000", "0.0.0.0:9000", false},
		{"a-hostname-is-kept", "localhost:8080", "localhost:8080", false},
		{"an-IPv6-host-is-kept", "[::1]:8080", "[::1]:8080", false},
		{"highest-port", "65535", "127.0.0.1:65535", false},
		{"not-a-port", "abc", "", true},
		{"port-with-a-suffix", "8080x", "", true},
		{"host-without-a-port", "localhost:", "", true},
		{"port-zero", "0", "", true},
		{"port-too-large", "65536", "", true},
		{"negative-port", "-1", "", true},
		{"a-URL", "http://127.0.0.1:8080", "", true},
		{"too-many-colons", "a:b:c", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAddr(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseAddr(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("parseAddr(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
