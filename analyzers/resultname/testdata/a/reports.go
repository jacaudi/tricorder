package a

import "database/sql"

func pointer() (node *Node) { // want `result node repeats its type \*Node; rename it \(Go code review comments: named result parameters\)`
	return
}

func value() (node Node) { // want `result node repeats its type Node; rename it`
	return
}

func qualified() (db *sql.DB) { // want `result db repeats its type \*sql.DB; rename it`
	return
}

func qualifiedValue() (db sql.DB) { // want `result db repeats its type sql.DB; rename it`
	return
}

func caseInsensitive() (NODE *Node) { // want `result NODE repeats its type \*Node; rename it`
	return
}

func sameCase() (config Config) { // want `result config repeats its type Config; rename it`
	return
}

func generic[T any]() (list List[T]) { // want `result list repeats its type List\[T\]; rename it`
	return
}

func genericPointer[T any]() (list *List[T]) { // want `result list repeats its type \*List\[T\]; rename it`
	return
}

func aliased() (node NodeAlias) { // want `result node repeats its type NodeAlias; rename it`
	return
}

func aliasedPointer() (node *NodeAlias) { // want `result node repeats its type \*NodeAlias; rename it`
	return
}

func aliasOfPointer() (node NodePtr) { // want `result node repeats its type NodePtr; rename it`
	return
}

// Each offending name is reported once, at the name.
func several() (node *Node, db *sql.DB, err error) { // want `result node repeats` `result db repeats`
	return
}

// Only the name that repeats the type is reported in a grouped field.
func grouped() (node, other *Node) { // want `result node repeats`
	return
}

// Only the predeclared error is exempt (D219); a concrete error type is not.
func concreteError() (myErr *myErr) { // want `result myErr repeats its type \*myErr; rename it`
	return
}

// Node returns the next node.
func (n *Node) Next() (node *Node) { // want `result node repeats its type \*Node; rename it`
	return
}

var literal = func() (node *Node) { // want `result node repeats its type \*Node; rename it`
	return
}

// A literal inside a function is reported; the function type in nested's own
// result list is not a declaration.
func nested() func() (config *Config) {
	return func() (config *Config) { // want `result config repeats its type \*Config; rename it`
		return
	}
}
