// Package typeident identifies types for the analyzers that check them: named
// types by import path and type name, looking through type aliases, the
// predeclared error type and the types that implement it, types with a nil
// value, a method's receiver base type, and the Secret type's name.
package typeident
