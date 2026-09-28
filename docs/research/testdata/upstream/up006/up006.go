// Package up006 shows a Get-prefixed getter.
package up006

// Account is a fixture type.
type Account struct{ owner string }

// GetOwner returns the owner.
func (a *Account) GetOwner() string { return a.owner } // UP-6: Get prefix on getter
