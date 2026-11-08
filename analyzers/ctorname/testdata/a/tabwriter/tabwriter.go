package tabwriter

// Writer is a writer.
type Writer struct{}

// NewTabWriter spells the package name as two words.
func NewTabWriter() *Writer { return nil } // want `^constructor NewTabWriter repeats the package name; call it New \(Effective Go: package names\)$`

// NewTabWriterFor spells the package name as two words, then has a rest.
func NewTabWriterFor(n int) *Writer { return nil } // want `^NewTabWriterFor repeats the package name; call it NewFor \(Google style: repetitive with package\)$`

// NewTab is only part of the package name.
func NewTab() *Writer { return nil }

// NewWriter is the other part of the package name.
func NewWriter() *Writer { return nil }

// NewTabbed shares only a prefix with a word of the package name.
func NewTabbed() *Writer { return nil }
