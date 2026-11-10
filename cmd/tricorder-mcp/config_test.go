package main

import (
	"net"
	"strconv"
	"testing"
)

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

// FuzzParseAddr holds parseAddr to what its comment promises: "" stays "" (stdio), and
// anything else it accepts is a host:port with a non-empty host and a port of 1 to
// 65535, which parses back to itself.
func FuzzParseAddr(f *testing.F) {
	for _, seed := range []string{
		"", "8080", ":8080", "0.0.0.0:9000", "localhost:8080", "[::1]:8080", "65535",
		"abc", "8080x", "localhost:", "0", "65536", "-1", "http://127.0.0.1:8080", "a:b:c",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		got, err := parseAddr(raw)
		if err != nil {
			return
		}
		if raw == "" {
			if got != "" {
				t.Fatalf("parseAddr(%q) = %q, want stdio (empty)", raw, got)
			}
			return
		}
		host, portText, err := net.SplitHostPort(got)
		if err != nil {
			t.Fatalf("parseAddr(%q) = %q, which is not host:port: %v", raw, got, err)
		}
		if port, err := strconv.ParseUint(portText, 10, 16); err != nil || port == 0 {
			t.Errorf("parseAddr(%q) = %q, want a port of 1 to 65535", raw, got)
		}
		if host == "" {
			t.Errorf("parseAddr(%q) = %q, want a host", raw, got)
		}
		if again, err := parseAddr(got); err != nil || again != got {
			t.Errorf("parseAddr(%q) = %q, which parses again as %q (%v)", raw, got, again, err)
		}
	})
}
