package suffix

import rx "regexp" // want `^import "regexp" is renamed to rx without a collision; drop the alias \(Go code review comments: imports\)$`

// S has a field named like the package, which collides with nothing.
type S struct{ regexp string }

// Re compiles s.
func (s S) Re() *rx.Regexp { return rx.MustCompile(s.regexp) }
