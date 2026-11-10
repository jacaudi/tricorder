// Package zap is a minimal offline stub of go.uber.org/zap for tests.
package zap

// Field mirrors zap.Field.
type Field struct{}

// Error mirrors zap.Error.
func Error(err error) Field { return Field{} }

// Logger mirrors zap.Logger.
type Logger struct{}

// Error mirrors zap.Logger.Error.
func (l *Logger) Error(msg string, fields ...Field) {}

// Fatal mirrors zap.Logger.Fatal.
func (l *Logger) Fatal(msg string, fields ...Field) {}

// With mirrors zap.Logger.With.
func (l *Logger) With(fields ...Field) *Logger { return l }

// Sugar mirrors zap.Logger.Sugar.
func (l *Logger) Sugar() *SugaredLogger { return &SugaredLogger{} }

// SugaredLogger mirrors zap.SugaredLogger.
type SugaredLogger struct{}

// Errorw mirrors zap.SugaredLogger.Errorw.
func (s *SugaredLogger) Errorw(msg string, keysAndValues ...any) {}
