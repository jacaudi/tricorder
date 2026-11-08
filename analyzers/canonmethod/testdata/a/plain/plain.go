package plain

// No interface fixes ToString here, so it is reported whatever its signature.
type temp float64

func (temp) ToString() string { return "" } // want `^ToString has a canonical method name but signature func\(\) string; use the signature String\(\) string or another name \(Effective Go: interface names\)$`
