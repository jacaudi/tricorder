// Package app is the module root: with the application setting it is still
// library code, because another module can import it.
package app

import "log/slog"

func Start() {
	slog.Info("started") // want `^library code logs at Info via slog\.Info;`
}
