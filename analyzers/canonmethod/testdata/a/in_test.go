package a

type tcase struct{}

// Test files are checked too.
func (tcase) Close() {} // want `^Close has a canonical method name but signature func\(\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`
