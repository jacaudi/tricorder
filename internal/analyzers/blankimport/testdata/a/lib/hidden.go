package lib

// The blank imports revive blank-imports skips: the previous import is a
// blank import other than "embed" on the line directly above (C7). A want
// comment on the import's line would comment it, so these sit up here.
//
// want +4 `^blank import of "crypto/sha512" in a library package; move it to package main or a test \(Google style: blank imports\)$`
// want +4 `^blank import of "hash/crc32" in a library package;`
import (
	_ "crypto/sha256"
	_ "crypto/sha512"
	_ "hash/crc32"

	_ "hash/adler32"
)

// want +2 `^blank import of "hash/maphash" in a library package;`
import _ "hash/fnv"
import _ "hash/maphash"
