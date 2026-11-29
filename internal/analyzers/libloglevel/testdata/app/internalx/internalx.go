// Package internalx is not an internal element, so it is library code.
package internalx

import "log/slog"

func Run(logger *slog.Logger) {
	logger.Error("failed") // want `^library code logs at Error via logger\.Error;`
}
