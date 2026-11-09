package a

// Node names itself in its own declaration, and is used once outside it.
type Node interface{ Kids() []Node }

// Visit uses Node.
func Visit(Node) {}

// Tree names itself in its own declaration and nowhere else is it used.
type Tree interface{ Children() []Tree }
