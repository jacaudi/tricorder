// Package fourneg shares an alias that nothing justifies.
package fourneg

import nu "net/url" // want `^import "net/url" is renamed to nu without a collision; drop the alias \(Go code review comments: imports\)$`

var _ = nu.Parse
