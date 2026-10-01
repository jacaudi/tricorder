package a

type Name string

const (
	named       = "named"
	typed  Name = "typed"
	yes         = true
	no          = false
	number      = 7
)

func probe(any) {}

func cases(dynamic string, flag bool) {
	probe("literal")     // want `string "literal"`
	probe(named)         // want `string "named"`
	probe(typed)         // want `string "typed"`
	probe("con" + "cat") // want `string "concat"`
	probe("")            // want `string ""`
	probe(`raw "quote"`) // want `string "raw \\"quote\\""`

	probe(true)   // want `true`
	probe(yes)    // want `true`
	probe(1 == 1) // want `true`

	probe(false)        // want `neither`
	probe(no)           // want `neither`
	probe(number)       // want `neither`
	probe('x')          // want `neither`
	probe(dynamic)      // want `neither`
	probe(flag)         // want `neither`
	probe(dynamic + "") // want `neither`
	probe(nil)          // want `neither`
}
