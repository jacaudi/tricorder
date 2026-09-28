// Package up070 shows an unexported global without a leading underscore.
package up070

const defaultPort = 8080 // UP-70: unexported global not prefixed with _

// Port returns the default port.
func Port() int { return defaultPort }
