package a

type options struct {
	retries int
	name    string
}

type rect struct{ min, max point }

func render(options) string { return "" }

// --- Keyed composite literals: a struct field key names a field, not a
// variable, so condition 5 does not look it up in scope. ---

func keyedLiteral() *point {
	p := point{x: 1, y: 2}
	return &p // want `^p is declared only to take its address; use &point\{x: 1, y: 2\} \(Effective Go`
}

func keyedAtDistance() *point {
	p := point{x: 1}
	mutate()
	return &p // want `^p is declared only to take its address; use &point\{x: 1\} \(Effective Go`
}

func keyedNested() *rect {
	r := rect{min: point{x: 1}, max: point{y: 2}}
	return &r // want `^r is declared only to take its address; use &rect\{min: point\{x: 1\}, max: point\{y: 2\}\} \(Effective Go`
}

func keyedVariable(n int) *point {
	p := point{x: n}
	return &p // want `^p is declared only to take its address; use &point\{x: n\} \(Effective Go`
}

func keyedVariableGap(n int) *point {
	p := point{x: n}
	mutate()
	return &p
}

// A keyed literal as an argument of the initializer's call.
func keyedArgument() *string {
	s := render(options{retries: 3})
	return &s // want `^s is declared only to take its address; use new\(render\(options\{retries: 3\}\)\) \(Go 1\.26\)$`
}

func keyedArgumentGap() *string {
	s := render(options{retries: 3})
	mutate()
	return &s
}

// A field named like a local at the &x is not a lookup of that local.
func fieldNamedLikeLocal() *point {
	p := point{x: 1}
	{
		x := 2
		_ = x
		return &p // want `^p is declared only to take its address; use &point\{x: 1\} \(Effective Go`
	}
}

func keyedValueShadowed(n int) *point {
	p := point{x: n}
	{
		n := 2
		_ = n
		return &p
	}
}

// A map key is an expression, so it is still resolved at the &x.
const key = "a"

func mapKeyShadowed() *map[string]int {
	m := map[string]int{key: 1}
	{
		const key = "b"
		_ = key
		return &m
	}
}

func mapKeyKept() *map[string]int {
	m := map[string]int{key: 1}
	{
		return &m // want `^m is declared only to take its address; use &map\[string\]int\{key: 1\} \(Effective Go`
	}
}
