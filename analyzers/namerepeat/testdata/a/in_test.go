package a

type tcase struct{}

// Test files are checked too.
func (c *tcase) runTcase(wantStr string) {} // want `^method runTcase repeats its receiver type tcase; drop it from the name \(Google best practices: avoid repetition\)$` `^wantStr repeats its type string; drop the suffix \(Google style: repetitive with type\)$`
