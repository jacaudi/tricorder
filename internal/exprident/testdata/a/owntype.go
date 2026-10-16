package a

import (
	"slices"
	"time"
)

const typedConst time.Duration = 5

func owntype(e any) {}

type ownT struct{ f int }

func ownG[T any](T) {}

func ownG2[A, B any](A, B) {}

func owntypes(n uint, x int, s []int, p *int, t ownT, i any, ch chan int, m map[string]int) {
	owntype(x)             // want `^own type$`
	owntype((x))           // want `^own type$`
	owntype(t.f)           // want `^own type$`
	owntype(s[0])          // want `^own type$`
	owntype(m["k"])        // want `^own type$`
	owntype(*p)            // want `^own type$`
	owntype(i.(int))       // want `^own type$`
	owntype(s[1:])         // want `^own type$`
	owntype(time.Now())    // want `^own type$`
	owntype(int64(x))      // want `^own type$`
	owntype(time.UTC)      // want `^own type$`
	owntype(5)             // want `^not own type$`
	owntype(typedConst)    // want `^not own type$`
	owntype(1 << n)        // want `^not own type$`
	owntype(x < 2)         // want `^not own type$`
	owntype(x + 1)         // want `^not own type$`
	owntype(-x)            // want `^not own type$`
	owntype(<-ch)          // want `^not own type$`
	owntype(&x)            // want `^not own type$`
	owntype(ownT{})        // want `^not own type$`
	owntype(func() {})     // want `^not own type$`
	owntype(complex(1, 2)) // want `^not own type$`
	owntype(len("abc"))    // want `^not own type$`
	owntype(nil)           // want `^not own type$`
}

// A generic function takes its type arguments from where it is written unless
// they are all explicit. A partial instantiation counts even when constraint
// inference completes it (slices.Sort[[]int]). owntypeOf's explicit type
// argument gives the generic operand a type to infer from.
func owntypesGeneric() {
	owntype(ownG[int])                       // want `^own type$`
	owntype(ownG2[int, string])              // want `^own type$`
	owntype(slices.Sort[[]int, int])         // want `^own type$`
	owntype(slices.Sort[[]int])              // want `^not own type$`
	owntypeOf[func(int)](ownG)               // want `^not own type$`
	owntypeOf[func([]int)](slices.Sort)      // want `^not own type$`
	owntypeOf[func(int, string)](ownG2[int]) // want `^not own type$`
}

func owntypeOf[F any](e F) {}
