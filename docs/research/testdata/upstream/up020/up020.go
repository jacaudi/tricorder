// Package up020 shows printf wrappers not ending in f.
package up020

import "fmt"

// Logger collects messages.
type Logger struct{ lines []string }

// Log appends a formatted line.
func (l *Logger) Log(format string, args ...any) { // UP-20: void printf wrapper without f suffix
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// Lines returns the collected lines.
func (l *Logger) Lines() []string { return l.lines }

// Message formats a message.
func Message(format string, args ...any) string { return fmt.Sprintf(format, args...) } // UP-20: value-returning printf wrapper without f suffix
