// Package a declares variables named count in every form.
package a

import (
	"example.com/pn/count"
	"example.com/pn/user"
)

// T has a field named user, which shadows nothing.
type T struct{ user user.ID }

func (T) user2() {}

var _ = count.Inc

func _() {}

// Local declares a local.
func Local() int {
	count := count.Inc(0)
	return count
}

// Param takes a parameter.
func Param(count int) int { return count }

// Result names a result.
func Result() (count int) { return 0 }

// Range ranges.
func Range() {
	for count := range 3 {
		_ = count
	}
}

// Switch has a type-switch guard, with two clauses.
func Switch(x any) {
	switch count := x.(type) {
	case int:
		_ = count
	case string:
		_ = count
	}
}
