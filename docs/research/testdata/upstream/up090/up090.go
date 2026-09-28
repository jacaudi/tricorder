// Package up090 shows keyed literals that spell out zero values.
package up090

// Config configures a thing.
type Config struct {
	Name    string
	Retries int
}

// Default returns the default config.
func Default() Config {
	return Config{Name: "x", Retries: 0} // UP-90: zero-value field spelled out
}
