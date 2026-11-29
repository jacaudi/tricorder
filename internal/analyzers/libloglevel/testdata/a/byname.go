package a

import (
	"context"
	"log/slog"
)

// The by-name forms forbidigo used to report (D7): calls, function and
// method values, and method expressions.

func ByName(ctx context.Context, logger *slog.Logger, s Service) {
	slog.Info("started")                       // want `^library code logs at Info via slog\.Info; return the error, or log at Debug, and let the caller decide \(go-standards §7\)$`
	slog.WarnContext(ctx, "slow")              // want `^library code logs at Warn via slog\.WarnContext;`
	slog.ErrorContext(ctx, "failed")           // want `^library code logs at Error via slog\.ErrorContext;`
	logger.Info("started")                     // want `^library code logs at Info via logger\.Info;`
	logger.ErrorContext(ctx, "failed")         // want `^library code logs at Error via logger\.ErrorContext;`
	s.Warn("promoted")                         // want `^library code logs at Warn via s\.Warn;`
	logger.With("k", "v").InfoContext(ctx, "") // want `^library code logs at Info via logger\.With\("k", "v"\)\.InfoContext;`
	f := slog.Info                             // want `^library code logs at Info via slog\.Info;`
	g := logger.Warn                           // want `^library code logs at Warn via logger\.Warn;`
	h := (*slog.Logger).Error                  // want `^library code logs at Error via \(\*slog\.Logger\)\.Error;`
	f("value")
	g("value")
	h(logger, "value")

	slog.Debug("debug")
	logger.DebugContext(ctx, "debug")
	_ = slog.LevelInfo.String()
	var fake fakeLogger
	fake.Info("a different Info method")
	Warn := func(string) {}
	Warn("a local func")
}

func (fakeLogger) Info(string) {}
