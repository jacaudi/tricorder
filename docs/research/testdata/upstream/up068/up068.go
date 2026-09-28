// Package up068 shows flags defined outside package main.
package up068

import "flag"

// Register defines the library flags.
func Register(fs *flag.FlagSet) *string {
	return fs.String("addr", ":8080", "listen address") // UP-68: flag defined in a library
}

// Port defines a flag on the global command line.
func Port() *int {
	return flag.Int("port", 8080, "port") // UP-68: global flag defined in a library
}
