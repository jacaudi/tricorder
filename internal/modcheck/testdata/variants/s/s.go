// Package s imports r, so a package importing s reaches r transitively.
package s

import "fixture/variants/r"

// Via is r.Taker under another name.
type Via = r.Taker
