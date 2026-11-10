package a_test

import "a"

type ext struct{}

// External test packages are checked too.
func (ext) GetExt() int { return 0 } // want `^GetExt has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// GetExported satisfies a.Exported, which the package a this test imports declares.
func (ext) GetExported() int { return 0 }

var _ a.Exported = ext{}
