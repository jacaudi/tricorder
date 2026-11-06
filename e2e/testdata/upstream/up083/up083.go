// Package up083 shows long parameter lists and presence-only options.
package up083

import "fmt"

// Connect returns a connection string.
func Connect(host string, port int, user string, retries int) string { // UP-83: many params instead of an option struct or options
	return fmt.Sprintf("%s@%s:%d?retries=%d", user, host, port, retries)
}

// Option configures Dial.
type Option func(*settings)

type settings struct {
	failFast bool
}

// FailFast makes Dial stop at the first error.
func FailFast() Option { // UP-83: option signals by presence, takes no value
	return func(s *settings) { s.failFast = true }
}

// Dial reports whether addr would be dialed fail-fast.
func Dial(addr string, opts ...Option) bool {
	s := settings{} //nolint:tricorder // initstyle: incidental, not UP-86 evidence
	for _, o := range opts {
		o(&s)
	}
	return s.failFast && addr != ""
}

// ConnectAll returns a connection string with every setting spelled out.
func ConnectAll(host string, port int, user string, retries int, tls bool, timeoutSeconds int) string { // UP-83: 6 parameters (reported at the D61 threshold)
	return fmt.Sprintf("%s@%s:%d?retries=%d&tls=%t&timeout=%ds", user, host, port, retries, tls, timeoutSeconds)
}
