package suffix

import u "unicode" // want `^import "unicode" is renamed to u without a collision; drop the alias \(Go code review comments: imports\)$`

// M has a method named like the package, which collides with nothing.
type M struct{}

func (M) unicode() bool { return u.IsUpper('x') }
