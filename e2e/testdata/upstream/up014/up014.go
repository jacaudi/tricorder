// Package up014 shows names repeating receiver, parameter and result types.
package up014

import "io"

// Config is a fixture type.
type Config struct{ name string }

// WriteConfigTo writes the config.
func (c *Config) WriteConfigTo(w io.Writer) error { // UP-14: method repeats receiver type
	_, err := io.WriteString(w, c.name)
	return err
}

// MergeConfigs copies src into dst.
func MergeConfigs(dst, src *Config) { dst.name = src.name } // UP-14: func repeats param type

// BuildConfig returns a config.
func BuildConfig(name string) *Config { return &Config{name: name} } // UP-14: func repeats result type
