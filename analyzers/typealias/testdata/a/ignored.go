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
// spec's doc or the doc of a declaration with one spec.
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

// Defined types are not aliases.
type Name string

type Names []string

type Doer interface{ Do() }
