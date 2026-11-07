package a

type config struct{ Limit int }

var variable = 10

func constantOnTheRight(x int) bool {
	return x == Limit
}

func variableOnTheLeft(x int) bool {
	return variable == x
}

func fieldOnTheLeft(c config, x int) bool {
	return c.Limit == x
}

// A literal on the left is gocritic yodaStyleExpr's and staticcheck ST1017's.
func literalOnTheLeft(x int, s string) (bool, bool, bool) {
	return 0 == x, "a" != s, 'a' == x
}

func bothConstant() bool {
	const other = 10
	return Limit == other
}

func constantExpressionOnTheLeft(x int) (bool, bool, bool) {
	return Limit+1 == x, -Limit == x, (Limit + 1) == x
}

// Only == and != are reported.
func ordering(x int) (bool, bool, bool, bool) {
	return Limit < x, Limit > x, Limit <= x, Limit >= x
}

// The predeclared true and false belong to the boolean-expression linters.
func predeclared(b bool) (bool, bool) {
	return true == b, false != b
}

func nilOnTheLeft(p *int, e error) (bool, bool) {
	return nil == p, nil != e
}

func notAComparison(x int) int {
	return Limit + x
}
