package a

import (
	"bytes"
	"io"
	"sync/atomic"

	"a/other"
)

// Aliases of other packages' types are the migration and re-export shape.
type Buffer = bytes.Buffer

type Reader = io.Reader

type thing = other.Thing

type counter = atomic.Pointer[int]

type otherSource = other.Source[string]

// Pointer literals: a defined pointer type has no methods, so it would lose
// the pointee's.
type configRef = *Config

type intRef = *int

type ptrTo[T any] = *T

// A doc comment with Deprecated: marks a migration alias, whether it is the
// spec's doc or the doc of its declaration.
type (
	// Deprecated: use Config.
	OldConfig = Config
)

// Deprecated: use string.
type OldID = string

// OldNames lists names.
//
// Deprecated: use []string.
type OldNames = []string

// Deprecated: use Config.
type (
	LegacyConfig = Config
)

// The group's doc is each spec's when the spec has none, as go/doc reads it
// (reader.go readType), so neither alias of a group of two is reported.

// Deprecated: the group's doc is each spec's when the spec has none.
type (
	first  = string
	second = Config
)

// Defined types are not aliases.
type Name string

type Names []string

type Doer interface{ Do() }
