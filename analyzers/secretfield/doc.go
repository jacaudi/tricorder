// Package secretfield reports ways a Secret escapes its redaction: a struct
// holding one in an unexported field without its own Format and LogValue,
// %p on a Secret, and a config field that looks like a secret but is a plain
// string (go-standards §15.2).
package secretfield
