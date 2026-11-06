package a

import "a/other"

type config struct{ n int } // want `^not option$`

// Option types: a func type taking *S, with no result or an error result,
// or an interface of one unexported method taking *S.
type (
	Option      func(*config)               // want `^option$`
	ErrOption   func(*config) error         // want `^option$`
	IfaceOption interface{ apply(*config) } // want `^option$`
	marker      interface{ apply(*config) } // want `^option$`
	EmbedOption interface{ marker }         // want `^option$`
)

// An alias of an option type is one, and the checks look through an alias of
// the pointer type.
type (
	OptAlias         = Option     // want `^option$`
	cfgPtr           = *config    // want `^not option$`
	AliasParamOption func(cfgPtr) // want `^option$`
)

// A defined struct type is a struct.
type namedConfig config // want `^not option$`

type NamedOption func(*namedConfig) // want `^option$`

// A generic type is judged by its declaration: *T is not a pointer to a
// struct, *config is.
type (
	GenOption[T any] func(*T)      // want `^not option$`
	GenConfig[T any] func(*config) // want `^option$`
)

// Not option types.
type (
	ValOption  func(config)                // want `^not option$`
	TwoParams  func(*config, int)          // want `^not option$`
	BoolResult func(*config) bool          // want `^not option$`
	PtrInt     func(*int)                  // want `^not option$`
	Exported   interface{ Apply(*config) } // want `^not option$`
	TwoMethods interface {                 // want `^not option$`
		apply(*config)
		check(*config)
	}
	NoParamIface interface{ apply() } // want `^not option$`
	Empty        any                  // want `^not option$`
)

// Another package's option type is not an option type of this package; an
// unnamed func type is not one either.
var (
	foreign  other.Option   // want `^not option$`
	unnamed  func(*config)  // want `^not option$`
	instance GenConfig[int] // want `^option$`
)
