package a

import "database/sql"

func errorResult() (err error) {
	return
}

// The error exemption is case-insensitive, like the comparison (D219).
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

// A function type and an interface method are not declarations or literals.
type finder func() (node *Node)

type source interface {
	Open() (db *sql.DB)
}

var fnLiteral = func() (n *Node) {
	return
}
