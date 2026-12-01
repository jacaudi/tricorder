// Package modrules is the registry of tricorder module's rules. Each rule is a
// package of its own under internal/modrules/<rule>, importing modcheck and
// never a sibling; adding one is a new package plus one line in All (D234).
package modrules
