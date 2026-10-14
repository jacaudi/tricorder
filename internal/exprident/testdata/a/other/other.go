package other

// V and W are package-level variables for qualified-member cases.
var V, W int

// C is a package-level constant.
const C = 3

// Generic is a generic function; Generic[int] indexes a function value.
func Generic[T any](T) {}
