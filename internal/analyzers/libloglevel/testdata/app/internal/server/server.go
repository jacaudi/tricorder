// Package server is under internal/: with the application setting it is
// application code, which no other module can import, and is not checked.
package server

import "log/slog"

func Serve(logger *slog.Logger) {
	logger.Info("serving")
	logger.Warn("slow")
}
