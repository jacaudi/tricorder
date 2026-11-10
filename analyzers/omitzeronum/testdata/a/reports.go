package a

import "time"

// Level is a named integer type; Flag a named bool; Ratio a named float.
type (
	Level int
	Flag  bool
	Ratio float64
)

// Count is an alias of int.
type Count = int

type Config struct {
	Enabled bool          `json:"enabled,omitempty"` // want `json tag on Enabled uses omitempty on a bool field; use omitzero, which omits the same zero value \(Go 1\.24\)`
	Port    int           `json:"port,omitempty"`    // want `json tag on Port uses omitempty on a int field`
	Small   int8          `json:"small,omitempty"`   // want `json tag on Small uses omitempty on a int8 field`
	Big     uint64        `json:"big,omitempty"`     // want `json tag on Big uses omitempty on a uint64 field`
	Ptr     uintptr       `json:"ptr,omitempty"`     // want `json tag on Ptr uses omitempty on a uintptr field`
	Rate    float64       `json:"rate,omitempty"`    // want `json tag on Rate uses omitempty on a float64 field`
	Cplx    complex128    `json:"cplx,omitempty"`    // want `json tag on Cplx uses omitempty on a complex128 field`
	Verbose Flag          `json:"verbose,omitempty"` // want `json tag on Verbose uses omitempty on a Flag field`
	Depth   Level         `json:"depth,omitempty"`   // want `json tag on Depth uses omitempty on a Level field`
	Ratio   Ratio         `json:"ratio,omitempty"`   // want `json tag on Ratio uses omitempty on a Ratio field`
	Total   Count         `json:"total,omitempty"`   // want `json tag on Total uses omitempty on a Count field`
	Wait    time.Duration `json:"wait,omitempty"`    // want `json tag on Wait uses omitempty on a time.Duration field`
}

// The option is found anywhere after the name, and the name may be empty.
type Options struct {
	A int `json:",omitempty"`                // want `json tag on A uses omitempty`
	B int `json:"b,string,omitempty"`        // want `json tag on B uses omitempty`
	C int `json:"c,omitempty,string"`        // want `json tag on C uses omitempty`
	D int `xml:"d" json:"d,omitempty" x:"y"` // want `json tag on D uses omitempty`
}

// One tag on several names is one diagnostic, at the tag, naming them all.
type Pair struct {
	X, Y int `json:"xy,omitempty"` // want `json tag on X, Y uses omitempty on a int field`
}

// An embedded field is named by its type.
type Embeds struct {
	Level `json:",omitempty"` // want `json tag on Level uses omitempty on a Level field`
}

// A field of an anonymous struct and of a struct in a function counts.
type Nested struct {
	Inner struct {
		N int `json:"n,omitempty"` // want `json tag on N uses omitempty`
	} `json:"inner"`
}

func local() any {
	type row struct {
		N int `json:"n,omitempty"` // want `json tag on N uses omitempty`
	}
	return row{}
}

// An unexported field has a tag encoding/json ignores; the tag is still the
// wrong spelling.
type hidden struct {
	n int `json:"n,omitempty"` // want `json tag on n uses omitempty`
}

// A name of - with options is the key "-", not a skipped field.
type Dash struct {
	D int `json:"-,omitempty"` // want `json tag on D uses omitempty`
}

// The json key is found after others, whatever their values hold.
type Tags struct {
	A int `x:"a json:\"no\"" json:"a,omitempty"` // want `json tag on A uses omitempty`
	B int `x:"b c" json:"b,omitempty"`           // want `json tag on B uses omitempty`
	C int `  json:"c,omitempty"  x:"y"`          // want `json tag on C uses omitempty`
	D int `json:"d,,omitempty"`                  // want `json tag on D uses omitempty`
}
