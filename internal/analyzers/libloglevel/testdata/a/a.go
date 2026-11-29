package a

import (
	"context"
	"log/slog"
)

const LevelNotice = slog.Level(2)

func Levels(ctx context.Context, logger *slog.Logger) {
	slog.Log(ctx, slog.LevelInfo, "started")                        // want `^library code logs at Info via slog\.Log; return the error, or log at Debug, and let the caller decide \(go-standards §7\)$`
	slog.LogAttrs(ctx, slog.LevelWarn, "slow", slog.Int("ms", 900)) // want `^library code logs at Warn via slog\.LogAttrs;`
	logger.Log(ctx, slog.LevelError, "failed")                      // want `^library code logs at Error via logger\.Log;`
	logger.LogAttrs(ctx, slog.LevelError+4, "fatal")                // want `^library code logs at 12 via logger\.LogAttrs;`
	logger.Log(ctx, LevelNotice, "notice")                          // want `^library code logs at 2 via logger\.Log;`
	logger.Log(ctx, 8, "untyped constant")                          // want `^library code logs at Error via logger\.Log;`
	logger.With("k", "v").Log(ctx, slog.LevelInfo+1, "derived")     // want `^library code logs at 1 via logger\.With\("k", "v"\)\.Log;`
	(logger.Log)(ctx, slog.LevelWarn, "parenthesized")              // want `^library code logs at Warn via \(logger\.Log\);`
	slog.Default().LogAttrs(ctx, slog.LevelInfo, "default logger")  // want `^library code logs at Info via slog\.Default\(\)\.LogAttrs;`
	slog.Log(ctx, slog.LevelDebug, "debug")                         // Debug is allowed.
	slog.Log(ctx, slog.LevelInfo-1, "below info")                   // Below Info is allowed.
	logger.LogAttrs(ctx, slog.LevelDebug, "debug")                  // Debug is allowed.

	aVeryLongLoggerVariableNameForThisTest := logger
	aVeryLongLoggerVariableNameForThisTest.Log(ctx, slog.LevelWarn, "long") // want `^library code logs at Warn via …\.Log;`
}

type Service struct {
	*slog.Logger
}

func (s Service) Run(ctx context.Context) {
	s.Log(ctx, slog.LevelWarn, "promoted") // want `^library code logs at Warn via s\.Log;`
}

func Runtime(ctx context.Context, logger *slog.Logger, level slog.Level) {
	logger.Log(ctx, level, "the caller picks the level")
	slog.Log(ctx, level, "the caller picks the level")
}

// Not slog's Log.

type fakeLogger struct{}

func (fakeLogger) Log(context.Context, slog.Level, string) {}

func Log(context.Context, slog.Level, string) {}

func Others(ctx context.Context, l fakeLogger) {
	l.Log(ctx, slog.LevelError, "a different Log method")
	Log(ctx, slog.LevelError, "a different Log function")
	slog.Info("reported by name")        // want `^library code logs at Info via slog\.Info;`
	slog.Default().Error("and this one") // want `^library code logs at Error via slog\.Default\(\)\.Error;`
}
