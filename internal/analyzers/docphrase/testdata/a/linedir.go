package a

//line other.go:500
// want +3 `^note FIXME: has no owner; write FIXME\(owner\): \(Go doc comments: notes\)$`
/*
Block after a line directive.
FIXME: second line.
*/
func lineDirective() {}
