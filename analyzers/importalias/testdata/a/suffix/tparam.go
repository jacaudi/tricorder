package suffix

import p "path" // want `^alias p avoids a local name; call it pathpkg \(Google style: import renaming\)$`

// G names a type parameter like the package.
func G[path any](x path) string { return p.Base("x") }
