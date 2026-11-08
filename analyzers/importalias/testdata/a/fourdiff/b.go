package fourdiff

import nu "net/url" // want `^"net/url" is imported as nu here and urlpkg in a\.go; use one name \(Google style: import renaming\)$` `^import "net/url" is renamed to nu without a collision; drop the alias \(Go code review comments: imports\)$`

var _ = nu.Parse
