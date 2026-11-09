// Package lib is importable: other modules may instantiate its exported
// generics, so only the unexported ones are judged.
package lib

func Exported[T any](x T) T { return x }

func unexported[T any](x T) T { return x }

type Set[T any] struct{}

type set[T any] struct{}

func use() {
	_ = Exported(1)
	_ = unexported(1)
	_ = Set[int]{}
	_ = set[int]{}
}
