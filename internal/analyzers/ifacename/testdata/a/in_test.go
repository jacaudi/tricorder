package a

// Test files are checked too.
type Testing interface { // want `^one-method interface Testing is not named with -er; name it with an agent noun built from its method Test \(Effective Go: interface names\)$`
	Test()
}

type Tester interface{ Test() }
