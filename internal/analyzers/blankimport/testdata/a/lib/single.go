package lib

// A comment above an ungrouped import declaration is the declaration's doc:
// the parser leaves ImportSpec.Doc nil. revive blank-imports reads only the
// spec's own Doc and Comment, so it reports this import; blankimport leaves it
// to revive and does not report it twice.
import _ "image/draw"
