package a

import "slices"

func f(a, b int) int { return a + b }

func ok() bool { return true }

func conditions(a, b int) {
	if a > 0 && // want `if condition is broken across lines; keep it on one line, extracting locals if it is long \(Google style: conditionals and loops\)`
		b > 0 {
		return
	}
	if x := // want `if condition is broken across lines`
		f(a, b); x > 0 {
		return
	}
	if x := f(a, b); x > 0 && // want `if condition is broken across lines`
		x < 5 {
		return
	}
	if a > 0 {
		return
	} else if b > 0 && // want `if condition is broken across lines`
		a < 0 {
		return
	}
	// A break inside a call is the call's; the break at && is not.
	if f(a, // want `if condition is broken across lines`
		b) > 0 &&
		a < 0 {
		return
	}
	if a == // want `if condition is broken across lines`
		(point{
			x: 1,
		}).x && b > 0 {
		return
	}
	if (point{ // want `if condition is broken across lines`
		x: 1,
	}).x == a &&
		b > 0 {
		return
	}
	for i := 0; i < 3; i++ {
	}
	for i := 0; i < // want `for condition is broken across lines`
		3; i++ {
	}
	for i := 0; i < 3; i += // want `for condition is broken across lines`
		1 {
	}
	for a < 3 && // want `for condition is broken across lines`
		b < 3 {
		a++
	}
	for _, v := range // want `for condition is broken across lines`
	slices.Repeat([]int{1}, 2) {
		_ = v
	}
	switch x := // want `switch condition is broken across lines`
		f(a, b); x {
	}
	switch a + // want `switch condition is broken across lines`
		b {
	}
	switch v := // want `switch condition is broken across lines`
		any(a).(type) {
	case int:
		_ = v
	}
	switch x := f(a, b); x { // an unbroken header
	}
}

type point struct{ x int }
