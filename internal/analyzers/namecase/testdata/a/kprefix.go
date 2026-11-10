package a

const kMaxSize = 20 // want `^constant kMaxSize has a k prefix; use MixedCaps without it \(Google style: constant names\)$`

// KMaxUsersPergroup is exported.
const KMaxUsersPergroup = 5 // want `^constant KMaxUsersPergroup has a k prefix; use MixedCaps without it \(Google style: constant names\)$`

// KHz is reported: the rule is K, an upper-case letter, a lower-case letter
// (Phase 5dg addendum §5.16, gate 1 S9), so a unit that spells that way is
// suppressed with a reason.
const KHz = 1000 // want `^constant KHz has a k prefix; use MixedCaps without it`

type kind int

const (
	kFirst  kind = iota // want `^constant kFirst has a k prefix; use MixedCaps without it`
	kSecond             // want `^constant kSecond has a k prefix; use MixedCaps without it`
)

func localConst() int {
	const kLocal = 1 // want `^constant kLocal has a k prefix; use MixedCaps without it`
	return kLocal
}

func twoNames() (int, int) {
	const kOne, kTwo = 1, 2 // want `^constant kOne has a k prefix` `^constant kTwo has a k prefix`
	return kOne, kTwo
}

// None of these is k, an upper-case letter, then a lower-case letter.
const (
	KB    = 1
	K8s   = 2
	Kind  = 3
	k     = 4
	K     = 5
	kb    = 6
	kx    = 7
	KBS   = 8
	other = 9
)

// Only constants are reported, not variables, functions, types or fields.
var kVar = 1

func kFunc(kParam int) int { return kParam }

type kType struct{ kField int }

func (kType) kMethod() {}

var _ = []any{kVar, kFunc, kType{}}

// A type switch's variable is a variable, never a constant.
func typeSwitchVar(anything any) {
	switch kSwitch := anything.(type) {
	case int:
		_ = kSwitch
	}
}
