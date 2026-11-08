package suffix

import srt "sort" // want `^alias srt avoids a local name; call it sortpkg \(Google style: import renaming\)$`

// P takes a parameter named like the package.
func P(sort []int) { srt.Ints(sort) }
