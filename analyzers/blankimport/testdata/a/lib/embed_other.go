package lib

import _ "embed" // want `^blank import of "embed" in a library package; move it to package main or a test \(Google style: blank imports\)$`

// mentions //go:embed data.txt in prose; that is not a directive.
