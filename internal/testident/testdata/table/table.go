package table

type row struct {
	name string
	want int
}

func rows() []row { return nil }

func mk() row { return row{} }

var pkgTests = []row{{name: "pkg"}}

func inRangeExpr() {
	for _, tt := range []row{ // want `table rows=3 map=false key=- value=tt`
		{"positional", 1},        // want `row name="positional"`
		{name: "keyed", want: 2}, // want `row name="keyed"`
		{want: 3},                // want `row name=-`
	} {
		_ = tt
	}
}

func soleLocal() {
	tests := []row{
		{name: "one"}, // want `row name="one"`
	}
	for i, tt := range tests { // want `table rows=1 map=false key=i value=tt`
		_, _ = i, tt
	}
}

func soleVar() {
	var tests = []row{
		{name: "one"}, // want `row name="one"`
	}
	for _, tt := range tests { // want `table rows=1 map=false key=- value=tt`
		_ = tt
	}
}

func pointerRows() {
	for _, tt := range []*row{ // want `table rows=2 map=false key=- value=tt`
		{name: "elided"},       // want `row name="elided"`
		&row{name: "explicit"}, // want `row name="explicit"`
	} {
		_ = tt
	}
}

func arrayRows() {
	for _, tt := range [...]row{ // want `table rows=1 map=false key=- value=tt`
		{name: "array"}, // want `row name="array"`
	} {
		_ = tt
	}
}

func indexedArrayRows() {
	for _, tt := range [...]row{ // want `table rows=2 map=false key=- value=tt`
		0: {name: "first"}, // want `row name="first"`
		2: {name: "third"}, // want `row name="third"`
	} {
		_ = tt
	}
}

func anonymousRows() {
	for _, tt := range []struct { // want `table rows=1 map=false key=- value=tt`
		name string
	}{
		{name: "anonymous"}, // want `row name="anonymous"`
	} {
		_ = tt
	}
}

func mapRows() {
	for k, tt := range map[string]row{ // want `table rows=2 map=true key=k value=tt`
		"first":  {name: "a"}, // want `key "first"` `row name="a"`
		"second": {want: 2},   // want `key "second"` `row name=-`
	} {
		_, _ = k, tt
	}
}

func keyOnly() {
	for i := range []row{ // want `table rows=1 map=false key=i value=-`
		{name: "x"}, // want `row name="x"`
	} {
		_ = i
	}
}

func assignedVariables() {
	var i int
	var tt row
	for i, tt = range []row{ // want `table rows=1 map=false key=i value=tt`
		{name: "assigned"}, // want `row name="assigned"`
	} {
		_, _ = i, tt
	}
}

func rowIsACall() {
	for _, tt := range []row{{name: "a"}, mk()} {
		_ = tt
	}
}

func rowIsAVariable(r row) {
	for _, tt := range []row{{name: "a"}, r} {
		_ = tt
	}
}

func reassigned() {
	tests := []row{{name: "a"}}
	tests = append(tests, row{name: "b"})
	for _, tt := range tests {
		_ = tt
	}
}

func addressTaken() {
	tests := []row{{name: "a"}}
	p := &tests
	for _, tt := range tests {
		_ = tt
	}
	_ = p
}

func fromParameter(tests []row) {
	for _, tt := range tests {
		_ = tt
	}
}

func fromPackageVariable() {
	for _, tt := range pkgTests {
		_ = tt
	}
}

func fromCall() {
	for _, tt := range rows() {
		_ = tt
	}
}

func notStructRows() {
	for _, tt := range []string{"a", "b"} {
		_ = tt
	}
}

func notALiteralTable() {
	for range 3 {
	}
}
