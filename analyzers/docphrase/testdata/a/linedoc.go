package a

// A line directive is dropped from a doc as go/doc drops it, so the file name
// it names, which spells a deprecation marker, is not read.
//line @deprecated.go:1
func lineDoc() {}
