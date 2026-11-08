package a

import "fmt"

// Imported is an import declaration, whose comment go/doc does not read. @deprecated
import "strings"

// Inline returns one. Deprecated: use Two. // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
func Inline() int { return 1 }

// Wide returns one.  Deprecated: only one space after a sentence end counts.
func Wide() int { return 1 }

// At returns one.
//
// @deprecated use Two. // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
func At() int { return 1 }

// Upper returns one.
//
// @DEPRECATED use Two. // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
func Upper() int { return 1 }

// Java returns one. @Deprecated // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
func Java() int { return 1 }

// NextLine returns one.
// Deprecated: use Two. The notice is on the line after a sentence, not joined to it.
func NextLine() int { return 1 }

// Own returns one.
//
// Deprecated: use Two.
func Own() int { return 1 }

// Lower returns one. deprecated: use Two. Only "Deprecated: " in its exact case counts.
func Lower() int { return 1 }

// Comma returns one, Deprecated: use Two. A sentence end, not a comma, must precede it.
func Comma() int { return 1 }

// Glued returns one.Deprecated: use Two. A space must follow the sentence end.
func Glued() int { return 1 }

// Bare returns one. Deprecated:
func Bare() int { return 1 }

// Split returns one.
// Deprecated: use Two. // the line above ends a sentence, but lines are not joined
func Split() int { return 1 }

/* BlockDoc returns one. Deprecated: use Two. // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$` */
func BlockDoc() int { return 1 }

// want +3 `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
/*
Multi returns one.
It is old. @deprecated use Two.
It is kept.
*/
func Multi() int { return 1 }

// Kind is a type.
type (
	// TypedSpec is documented on its spec. Deprecated: use Kind. // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
	TypedSpec int

	// Plain is documented on its spec.
	Plain int
)

// Group is a group of values, one of which is deprecated. @deprecated // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
const (
	// GroupA is a value.
	GroupA = 1

	// GroupB is a value. Deprecated: use GroupA. // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
	GroupB = 2
)

// Shared is a group whose specs have no doc, so each takes the group's. @deprecated // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
var (
	SharedA = 1
	SharedB = 2
	SharedC = 3
)

// Single is a single variable. Deprecated: use Two. // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
var Single = 1

// Directive returns one.
//
//nolint:staticcheck // calls the @deprecated Bar
func Directive() int { return 1 }

// Generate returns one.
//
//go:generate echo @deprecated. Deprecated: gone
func Generate() int { return 1 }

// Exported returns one.
//
//export Exported calls the @deprecated Bar
func Exported() int { return 1 }

// Extern returns one.
//
//extern extern_one is @deprecated
func Extern() int { return 1 }

// Spaced returns one.
// nolint:staticcheck calls the @deprecated Bar // want `^deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it \(Go doc comments: deprecations\)$`
func SpacedDirective() int { return 1 }

// Plain comments are not read.
func ordinary() int {
	// This is old. Deprecated: use Two. And @deprecated too.
	_ = strings.ToUpper("") + fmt.Sprint() // Deprecated: use Two. @deprecated
	return 1
}

// This detached comment is old. Deprecated: use Two. And @deprecated too.

// Field has a field whose doc is not read.
type Field struct {
	// X is a field. Deprecated: use Y.
	X int
}
