package a_test

// External test packages are checked too.
type Extending interface { // want `^one-method interface Extending is not named with -er; name it with an agent noun built from its method Extend \(Effective Go: interface names\)$`
	Extend()
}

type Extender interface{ Extend() }
