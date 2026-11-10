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

// An alias is compared by its own name, as written (D219).
func aliased() (nodeAlias NodeAlias) { // want `result nodeAlias repeats its type NodeAlias; rename it`
	return
}

func aliasedPointer() (nodeAlias *NodeAlias) { // want `result nodeAlias repeats its type \*NodeAlias; rename it`
	return
}

func aliasOfPointer() (nodePtr NodePtr) { // want `result nodePtr repeats its type NodePtr; rename it`
	return
}

func aliasOfQualified() (store Store) { // want `result store repeats its type Store; rename it`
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

// Next returns the next node.
func (n *Node) Next() (node *Node) { // want `result node repeats its type \*Node; rename it`
	return
}

var literal = func() (node *Node) { // want `result node repeats its type \*Node; rename it`
	return
}

// Every function type is checked: the literal, and the function type in
// nested's own result list.
func nested() func() (config *Config) { // want `result config repeats its type \*Config; rename it`
	return func() (config *Config) { // want `result config repeats its type \*Config; rename it`
		return
	}
}

type finder func() (node *Node) // want `result node repeats its type \*Node; rename it`

type source interface {
	Open() (db *sql.DB) // want `result db repeats its type \*sql.DB; rename it`
}
