package urls

// List is a list.
type List struct{}

// NewURLs splits as UR, Ls, which together spell the package name.
func NewURLs() *List { return nil } // want `^NewURLs repeats the package name; call it New \(Google style: repetitive with package\)$`

// NewURL is not the package name.
func NewURL() *List { return nil }
