package a

var global = 1

func probe(int) {}

func probeIn(int) {}

func pair() (int, int) { return 1, 2 }

func cases(param int, list []int) {
	defined := 1
	probe(defined) // want `value 1`

	var declared = 2
	probe(declared) // want `value 2`

	var late int
	late = 3
	probe(late) // want `value 3`

	var paren int
	(paren) = 4
	probe(paren) // want `value 4`

	first, second := 5, 6
	probe(first)  // want `value 5`
	probe(second) // want `value 6`

	var left, right = 7, 8
	probe(left)  // want `value 7`
	probe(right) // want `value 8`

	inLiteral := 9
	func() { probe(inLiteral) }() // want `value 9`

	reassigned := 1
	reassigned = 2
	probe(reassigned) // want `no sole value`

	setInLiteral := 1
	func() { setInLiteral = 2 }()
	probe(setInLiteral) // want `no sole value`

	fromCall, _ := pair()
	probe(fromCall) // want `no sole value`

	var specCall, _ = pair()
	probe(specCall) // want `no sole value`

	counted := 0
	counted++
	probe(counted) // want `no sole value`

	summed := 1
	summed += 2
	probe(summed) // want `no sole value`

	for index := range list {
		probe(index) // want `no sole value`
	}

	var element int
	for _, element = range list {
		probe(element) // want `no sole value`
	}

	ranged := 1
	for ranged = range list {
	}
	probe(ranged) // want `no sole value`

	multi := 1
	multi, _ = pair()
	probe(multi) // want `no sole value`

	var unset int
	probe(unset) // want `no sole value`

	valued := 1
	for _, valued = range list {
	}
	probe(valued) // want `no sole value`

	var accumulated int
	accumulated += 2
	probe(accumulated) // want `no sole value`

	probe(param) // want `no sole value`

	global = 2
	probe(global) // want `no sole value`

	func(inner int) {
		inner = 3
		probe(inner) // want `no sole value`
	}(0)
}

func outerVariable() {
	outer := 1
	func() {
		outer = 2
		probeIn(outer) // want `no sole value`
		inside := 3
		probeIn(inside) // want `value 3`
	}()
}

func addressTaken() {
	addressed := 1
	pointer := &addressed
	*pointer = 2
	probe(addressed) // want `no sole value`
}

func assignedParam(param int) {
	param = 9
	probe(param) // want `no sole value`
}

func namedResult() (result int) {
	result = 1
	probe(result) // want `no sole value`
	return result
}
