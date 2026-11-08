package four

import urlpkg "net/url"

// B has no local of its own; a.go justifies the alias.
func B() { _, _ = urlpkg.Parse("x") }
