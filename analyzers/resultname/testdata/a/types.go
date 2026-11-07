package a

import "database/sql"

// Node is a tree node.
type Node struct{ next *Node }

// Config is settings.
type Config struct{}

// List is a generic list.
type List[T any] struct{ items []T }

// NodeAlias aliases Node.
type NodeAlias = Node

// NodePtr aliases a pointer to Node.
type NodePtr = *Node

// Store aliases sql.DB.
type Store = sql.DB

// E aliases error.
type E = error

type myErr struct{}

func (*myErr) Error() string { return "" }
