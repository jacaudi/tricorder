package iface

// Logger is declared in an imported package, so it fixes its method's name.
type Logger interface {
	Record(format string, args ...any)
}
