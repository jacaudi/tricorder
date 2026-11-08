package a

import "unsafe"

func params(
	nameStr string, // want `^nameStr repeats its type string; drop the suffix \(Google style: repetitive with type\)$`
	nameString string, // want `^nameString repeats its type string; drop the suffix`
	str string,
	count int,
	isBool bool, // want `^isBool repeats its type bool; drop the suffix`
	byteCount int,
	topInt int, // want `^topInt repeats its type int; drop the suffix`
	sizeInt64 int64, // want `^sizeInt64 repeats its type int64; drop the suffix`
	sizeInt int64, // want `^sizeInt repeats its type int64; drop the suffix`
	sizeInt32 int,
	lengthInt int8, // want `^lengthInt repeats its type int8; drop the suffix`
	widthInt int16, // want `^widthInt repeats its type int16; drop the suffix`
	heightInt int32, // want `^heightInt repeats its type int32; drop the suffix`
	rateFloat float32, // want `^rateFloat repeats its type float32; drop the suffix`
	sizeInt8 int8, // want `^sizeInt8 repeats its type int8; drop the suffix`
	ratioFloat float64, // want `^ratioFloat repeats its type float64; drop the suffix`
	ratioFloat32 float32, // want `^ratioFloat32 repeats its type float32; drop the suffix`
	ratioFloat64 float32,
	xByte byte, // want `^xByte repeats its type byte; drop the suffix`
	yByte uint8,
	xRune rune, // want `^xRune repeats its type rune; drop the suffix`
	yRune int32,
	totalUint uint, // want `^totalUint repeats its type uint; drop the suffix`
	flagsUint uint32,
	flagsUint32 uint32, // want `^flagsUint32 repeats its type uint32; drop the suffix`
	sumInt uint,
	nameStrs string,
) {
}

// Each form that is not a predeclared basic type is out of scope (D164).
type Name string

type Number interface{ ~int | ~string }

func other[T ~string, N Number](
	nameStr Name,
	namePtrStr *string,
	namesStr []string,
	tStr T,
	nStr N,
	anyStr any,
	errStr error,
	countInt chan int,
	pointerPointer unsafe.Pointer,
	dataPointer unsafe.Pointer,
) {
}

// A type alias for a predeclared type is transparent.
type Text = string

func alias(nameStr Text) {} // want `^nameStr repeats its type string; drop the suffix`

// Struct fields are not in scope.
type holder struct {
	nameStr string
	topInt  int
}

// Results, receivers' siblings and locals are variables.
func results() (nameStr string, err error) { // want `^nameStr repeats its type string; drop the suffix`
	return
}

func locals() {
	nameStr := "x" // want `^nameStr repeats its type string; drop the suffix`
	var topInt int // want `^topInt repeats its type int; drop the suffix`
	var a, b = "a", 2
	_, _, _, _ = nameStr, topInt, a, b
	for indexInt := range 3 { // want `^indexInt repeats its type int; drop the suffix`
		_ = indexInt
	}
	for _, itemStr := range []string{"x"} { // want `^itemStr repeats its type string; drop the suffix`
		_ = itemStr
	}
	f := func(innerStr string) {} // want `^innerStr repeats its type string; drop the suffix`
	_ = f
	var _Str string
	var _ string
	_ = _Str
}

// A function type and an interface method have parameters too.
type callback func(nameStr string) // want `^nameStr repeats its type string; drop the suffix`

type store interface {
	Put(nameStr string) // want `^nameStr repeats its type string; drop the suffix`
}

// Constants use their default type when untyped.
const (
	untypedStr   = "x"  // want `^untypedStr repeats its type string; drop the suffix`
	untypedInt   = 1    // want `^untypedInt repeats its type int; drop the suffix`
	untypedFloat = 1.5  // want `^untypedFloat repeats its type float64; drop the suffix`
	untypedRune  = 'x'  // want `^untypedRune repeats its type rune; drop the suffix`
	untypedBool  = true // want `^untypedBool repeats its type bool; drop the suffix`
	untypedByte  = 'x'
	plain        = 1
)

const typedInt int = 1 // want `^typedInt repeats its type int; drop the suffix`

// Package-level variables are judged against the package scope and the universe.
var pkgNameStr = "x" // want `^pkgNameStr repeats its type string; drop the suffix`

var lenInt = 1

// A function without a body still has parameters.
func bodiless(nameStr string) // want `^nameStr repeats its type string; drop the suffix`
