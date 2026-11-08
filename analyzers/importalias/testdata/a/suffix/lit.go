package suffix

import h "html" // want `^alias h avoids a local name; call it htmlpkg \(Google style: import renaming\)$`

// Lit is a function literal whose parameter is named like the package.
var Lit = func(html string) string { return h.EscapeString(html) }
