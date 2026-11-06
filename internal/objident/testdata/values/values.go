package values

func called() {} // want `called only`

func deferred() {} // want `called only`

func started() {} // want `called only`

func parenthesized() {} // want `called only`

func recursive(n int) int { // want `called only`
	if n == 0 {
		return 0
	}
	return recursive(n - 1)
}

func calls() { // want `called only`
	called()
	defer deferred()
	go started()
	(parenthesized)()
	_ = recursive(1)
	generic[int]()
	pair[int, string]()
	T{}.method()
}

func assigned() {} // want `used as a value`

var handler func() = assigned

func passed() {} // want `used as a value`

func run(f func()) { f() } // want `called only`

func passes() { run(passed) } // want `called only`

func returned() {} // want `used as a value`

func returns() func() { return returned } // want `called only`

// T has methods called, taken as method values and as method expressions.
type T struct{}

func (T) method() {} // want `called only`

func (T) bound() {} // want `used as a value`

func (T) expression() {} // want `used as a value`

var (
	boundValue      = T{}.bound
	expressionValue = T.expression
)

// A use of an instantiation matches the generic declaration.
func generic[E any]() {} // want `called only`

func pair[K, V any]() {} // want `called only`

func instantiated[E any]() {} // want `used as a value`

var instance = instantiated[int]
