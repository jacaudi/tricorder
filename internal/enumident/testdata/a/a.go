package a

import "time"

type Status int // want `enum Status`

const (
	Active Status = iota
	Destroying
)

type Phase uint8 // want `enum Phase`

const (
	Starting Phase = iota + 1
	Running
)

type Flag uint

const (
	FlagA Flag = 1 << iota
	FlagB
)

type ByteSize float64

const (
	_           = iota
	KB ByteSize = 1 << (10 * iota)
	MB
)

type Unit int

const (
	UnitA Unit = 1 << (10 * (iota + 1))
	UnitB
)

type Single int

const OnlyOne Single = iota

type Port int

const (
	HTTP  Port = 80
	HTTPS Port = 443
)

type Name string

const (
	Alpha Name = "alpha"
	Beta  Name = "beta"
)

const (
	Short time.Duration = iota
	Long
)

type Mode int // want `enum Mode`

type modeAlias = Mode

const (
	ModeA modeAlias = iota
	ModeB
)

var VarA, VarB Status = 0, 1

// EnumType does not look through parentheses around iota (design D106).
type Wrapped int

const (
	WrappedA Wrapped = (iota)
	WrappedB
)

type WrappedOffset int

const (
	WrappedOffsetA WrappedOffset = (iota) + 1
	WrappedOffsetB
)
