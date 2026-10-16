package a

import "slices"

func instance(e any) {}

func instanceOf[F any](e F) {}

func plain(int) {}

func instG[T any](T) {}

func instG2[A, B any](A, B) {}

// Instance finds the instantiation a generic function's name records, for g
// and pkg.G alike, and nothing for any other expression. instanceOf's
// explicit type argument gives the generic operand a type to infer from.
func instances(x int) {
	instanceOf[func(int)](instG)               // want `^instance 1$`
	instanceOf[func([]int)](slices.Sort)       // want `^instance 2$`
	instanceOf[func(int, string)](instG2)      // want `^instance 2$`
	instanceOf[func(int, string)](instG2[int]) // want `^not instance$`
	instance(plain)                            // want `^not instance$`
	instance(x)                                // want `^not instance$`
	instance(slices.Max[[]int])                // want `^not instance$`
}
