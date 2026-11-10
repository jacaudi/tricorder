package a

import (
	"net/netip"
	"time"
)

// Zero is an integer type whose IsZero omitzero would call: its zero test is
// not the language's zero value, so the spelling is not interchangeable.
type Zero int

func (z Zero) IsZero() bool { return z == -1 }

// PtrZero declares IsZero on the pointer.
type PtrZero int

func (z *PtrZero) IsZero() bool { return z == nil }

// WrongZero has an IsZero that is not the func() bool omitzero calls.
type WrongZero int

func (z WrongZero) IsZero(x int) bool { return int(z) == x }

type Skips struct {
	Already  int            `json:"already,omitempty,omitzero"`
	Reversed int            `json:"reversed,omitzero,omitempty"`
	Zero     int            `json:"zero,omitzero"`
	Name     string         `json:"name,omitempty"`
	List     []int          `json:"list,omitempty"`
	Map      map[string]int `json:"map,omitempty"`
	Ptr      *int           `json:"ptr,omitempty"`
	Any      any            `json:"any,omitempty"`
	When     time.Time      `json:"when,omitempty"`
	Addr     netip.Addr     `json:"addr,omitempty"`
	Skip     int            `json:"-"`
	Plain    int            `json:"plain"`
	NoTag    int
	Name2    int             `json:"omitempty"`
	Yaml     int             `yaml:"y,omitempty"`
	Custom   Zero            `json:"custom,omitempty"`
	OnPtr    PtrZero         `json:"onptr,omitempty"`
	Struct   struct{ N int } `json:"struct,omitempty"`
}

// A field whose IsZero has another signature does not stop the report.
type Wrong struct {
	W WrongZero `json:"w,omitempty"` // want `json tag on W uses omitempty on a WrongZero field`
}

// A type parameter is no basic type.
type Gen[T ~int | ~float64] struct {
	V T `json:"v,omitempty"`
}

// An IsZero with another result is not the one omitzero calls.
type (
	IntZero   int
	TwoZero   int
	NoResult  int
	NamedBool bool
	NamedZero int
)

func (IntZero) IsZero() int           { return 0 }
func (TwoZero) IsZero() (bool, error) { return false, nil }
func (NoResult) IsZero()              {}
func (NamedZero) IsZero() NamedBool   { return false }

type OtherZeros struct {
	I IntZero   `json:"i,omitempty"` // want `json tag on I uses omitempty on a IntZero field`
	T TwoZero   `json:"t,omitempty"` // want `json tag on T uses omitempty on a TwoZero field`
	N NoResult  `json:"n,omitempty"` // want `json tag on N uses omitempty on a NoResult field`
	B NamedZero `json:"b,omitempty"` // want `json tag on B uses omitempty on a NamedZero field`
}

// A malformed tag has no json key.
type Malformed struct {
	A int `json:a,omitempty`
	B int `json "b,omitempty"`
	C int `json:"c,omitempty`
	D int `json:`
	E int `:"e,omitempty"`
	G int `x:"y\"`
	H int `json:"bad\q,omitempty"`
	I int `jsonx:"i,omitempty"`
	J int `xjson:"j,omitempty"`
	K int `:"k" json:"k,omitempty"`
	L int `a b:"x" json:"l,omitempty"`
}

// A complex kind is not reported: encoding/json's omitempty never omits a
// complex value, while omitzero omits a zero one, so the change would alter
// the output.
type Complexes struct {
	A complex64  `json:"a,omitempty"`
	B complex128 `json:"b,omitempty"`
	C Cplx       `json:"c,omitempty"`
}

// Cplx is a defined complex type.
type Cplx complex128
