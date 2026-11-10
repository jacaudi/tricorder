package a

import "database/sql"

func errorResult() (err error) {
	return
}

// A result of type error is exempt whatever its name (D219).
func capitalError() (Error error) {
	return
}

func shortName() (n *Node) {
	return
}

func otherName() (cfg Config) {
	return
}

func slice() (nodes []*Node) {
	return
}

func sliceOfValues() (node []Node) {
	return
}

func mapOfNodes() (node map[string]*Node) {
	return
}

// Two pointers are not one pointer removed.
func doublePointer() (node **Node) {
	return
}

func blank() (_ *Node) {
	return
}

func unnamed() *Node {
	return nil
}

func unnamedPair() (*Node, error) {
	return nil, nil
}

// A type parameter is not a named type.
func zero[T any]() (t T) {
	return
}

// A predeclared type is not a named type declared here.
func predeclared() (int int, str string) {
	return
}

// Parameters are not results.
func parameter(node *Node, db *sql.DB) {}

func receiver(node *Node) (n *Node) {
	return
}

// An alias is compared by its own name, not its target's (D219).
func aliasTargetName() (db Store, node NodeAlias) {
	return
}

func aliasOfPointerTargetName() (node NodePtr) {
	return
}

// The error exemption looks through an alias of error.
func aliasOfError() (e E) {
	return
}

var fnLiteral = func() (n *Node) {
	return
}

// A predeclared alias is not a name the author wrote: any any.
func universeAlias() (any any) {
	return
}
