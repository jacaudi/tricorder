package lib

// This comment describes the declaration, not the import.
import (
	_ "archive/zip"
)

// This comment describes the import declaration of a parenthesised group.
// want +3 `^blank import of "compress/gzip" in a library package;`
import (
	_ "archive/tar"
	_ "compress/gzip"
)
