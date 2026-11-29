// Package dotimport names slog's functions through a dot import.
package dotimport

import . "log/slog"

func Report() {
	Error("dot import") // want `^library code logs at Error via Error;`
}
