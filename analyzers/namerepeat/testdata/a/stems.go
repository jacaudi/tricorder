package a

// A name without its type suffix that is declared in the same scope is the
// author's second form of one value (D224).
func sameScope(limit int, limitStr string) {}

// The underscore between the stem and the suffix is not part of the stem.
func sameScopeUnderscore(depth int, depth_Str string) {}

// The suffix is the last word: the stem of depthStrStr is depthStr, not depth.
func sameScopeLastWord(depthStr int, depthStrStr string) {}

// Without depthStr declared, the same name is reported.
func lastWordFree(depthStrStr string) {} // want `^depthStrStr repeats its type string; drop the suffix`

func sameScopeLocal() {
	limit := 5
	limitStr := "5"
	_, _ = limit, limitStr
}

// The stem may be declared after the suffixed name.
func sameScopeAfter() {
	limitStr := "5"
	limit := 5
	_, _ = limit, limitStr
}

// Whatever the stem names counts: a constant, a type.
func sameScopeKinds() {
	const size = 1
	var sizeInt int
	type name struct{}
	var nameStr string
	_, _ = sizeInt, nameStr
}

var pkgLimit = 1

var pkgLimitStr = "1"

// A stem declared in an enclosing scope would be shadowed by the rename.
var level = 1

func enclosing() {
	levelStr := "1"
	_ = levelStr
	{
		valueInt := 1 // want `^valueInt repeats its type int; drop the suffix`
		_ = valueInt
	}
}

func enclosingLocal() {
	count := 1
	func() {
		countStr := "1"
		_ = countStr
	}()
	_ = count
}

// A stem in a sibling scope is no conflict.
func sibling() {
	{
		total := 1
		_ = total
	}
	totalStr := "1" // want `^totalStr repeats its type string; drop the suffix`
	_ = totalStr
}

// A stem that is a predeclared name, or a keyword, cannot be the new name.
func predeclared() {
	lenInt := 1
	copyStr := "x"
	typeStr := "x"
	rangeInt := 1
	_, _, _, _ = lenInt, copyStr, typeStr, rangeInt
}

// A stem declared in a scope nested below the name is shadowed by the rename:
// the inner declaration would hide the renamed variable.
func nestedRange(xs []string) {
	for _, idStr := range xs {
		id := len(idStr)
		_ = id
	}
}

func nestedBlock(cond bool) {
	limitStr := "1"
	if cond {
		limit := len(limitStr)
		_ = limit
	}
}

func nestedUse(prefix string, xs []string) {
	nameStr := prefix
	for _, name := range xs {
		if name == nameStr {
			return
		}
	}
}

func nestedLiteral() {
	countStr := "1"
	func() {
		count := len(countStr)
		_ = count
	}()
}

// A stem in an earlier scope that ended before the name is no conflict.
func earlierScope() {
	{
		span := 1
		_ = span
	}
	spanStr := "1" // want `^spanStr repeats its type string; drop the suffix`
	_ = spanStr
}

// A stem declared in another function does not matter to a local.
func otherFunction() {
	stretch := 1
	_ = stretch
}

func stretchLocal() {
	stretchStr := "1" // want `^stretchStr repeats its type string; drop the suffix`
	_ = stretchStr
}

// A package-level name conflicts with a stem declared in any scope of the
// package, as every function's scope nests in the package scope.
var tmpStr = "x"

func tmpUser() {
	tmp := 1
	_ = tmp
}

// Also a stem in a function that comes before the package-level name.
func gapUser() {
	gap := 1
	_ = gap
}

var gapStr = "x"
