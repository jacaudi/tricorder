package alias

import (
	grpc "strings"
	ios "unicode"
)

// A package name is not an identifier the rule renames.
var _ = grpc.ToUpper

var _ = ios.IsUpper
