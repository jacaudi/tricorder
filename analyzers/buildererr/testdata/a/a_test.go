package a

// TestOnly would be reported in a non-test file.
type TestOnly struct {
	out Out
	err error
}

func (b *TestOnly) Name(n string) (*TestOnly, error) { b.out.name = n; return b, nil }

func (b *TestOnly) Build() Out { return b.out }
