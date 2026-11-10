package a_test

import (
	"context"

	"a"
)

type ext struct{}

// External test packages are checked too.
func (ext) Close() {} // want `^Close has a canonical method name but signature func\(\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// Close satisfies a.Exported, which the package a this test imports declares.
type ctxFlusher struct{}

func (ctxFlusher) Flush(ctx context.Context) error { return nil }

var _ a.Exported = ctxFlusher{}
