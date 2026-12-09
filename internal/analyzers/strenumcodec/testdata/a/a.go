package a

import "errors"

type Env string

const (
	EnvDev  Env = "dev"
	EnvProd Env = "prod"
)

func (e Env) MarshalJSON() ([]byte, error) { return []byte(`"` + string(e) + `"`), nil } // want `^string enum Env declares MarshalJSON; a string enum already marshals as its value, so delete it \(go-standards §4\.3\)$`

func (e *Env) UnmarshalJSON([]byte) error { return nil } // want `^string enum Env declares UnmarshalJSON; validate in UnmarshalText, which encoding/json, viper's TextUnmarshallerHookFunc and flag\.TextVar all call \(go-standards §4\.3\)$`

type Region string

const (
	RegionEast Region = "east"
	RegionWest Region = "west"
)

func (r *Region) MarshalText() ([]byte, error) { return []byte(*r), nil }

func (r *Region) UnmarshalText(text []byte) error {
	switch Region(text) {
	case RegionEast, RegionWest:
		*r = Region(text)
		return nil
	default:
		return errors.New("unknown region")
	}
}

type Zone string

const (
	ZoneA Zone = "a"
	ZoneB Zone = "b"
)

func (z Zone) MarshalText() ([]byte, error) { return []byte(z), nil }

func (z *Zone) UnmarshalText(text []byte) error { *z = Zone(text); return nil }

type Shard string

const (
	ShardOne Shard = "one"
	ShardTwo Shard = "two"
)

func (s *Shard) MarshalText() ([]byte, error) { return []byte(*s), nil }

func (s Shard) UnmarshalText([]byte) error { return nil }

type Mode string

const (
	ModeOn  Mode = "on"
	ModeOff Mode = "off"
)

func (m Mode) MarshalJSON() ([]byte, error) { return []byte(`"` + string(m) + `"`), nil } // want `^string enum Mode declares MarshalJSON; a string enum already marshals as its value, so delete it \(go-standards §4\.3\)$`

func (m *Mode) UnmarshalText(text []byte) error { *m = Mode(text); return nil }

type Level string

const (
	LevelLow  Level = "low"
	LevelHigh Level = "high"
)

func (l Level) MarshalText() ([]byte, error) { return []byte(l), nil } // want `^string enum Level declares MarshalText without UnmarshalText; a string enum already marshals as its value, so add MarshalText only beside an UnmarshalText, to pair with it for flag\.TextVar \(go-standards §4\.3\)$`

func (l *Level) UnmarshalJSON([]byte) error { return nil } // want `^string enum Level declares UnmarshalJSON; validate in UnmarshalText, which encoding/json, viper's TextUnmarshallerHookFunc and flag\.TextVar all call \(go-standards §4\.3\)$`

// Color declares MarshalText here and UnmarshalText in b.go.
type Color string

const (
	ColorRed  Color = "red"
	ColorBlue Color = "blue"
)

func (c Color) MarshalText() ([]byte, error) { return []byte(c), nil }

type Secret string

const DefaultSecret Secret = "none"

func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"****"`), nil }

type Name string

func (n Name) MarshalText() ([]byte, error) { return []byte(n), nil }

type Status int

const (
	Active Status = iota
	Stopped
)

func (s Status) MarshalJSON() ([]byte, error) { return []byte(`"status"`), nil }

type Tier string

const TierGold Tier = "gold"

func (t Tier) MarshalText() ([]byte, error) { return []byte(t), nil }

// Hue's UnmarshalText is only in a_test.go, so the production build has no pair.
type Hue string

const (
	HueWarm Hue = "warm"
	HueCool Hue = "cool"
)

func (h Hue) MarshalText() ([]byte, error) { return []byte(h), nil } // want `^string enum Hue declares MarshalText without UnmarshalText; a string enum already marshals as its value, so add MarshalText only beside an UnmarshalText, to pair with it for flag\.TextVar \(go-standards §4\.3\)$`

// Ward pins a pointer-receiver MarshalText with no UnmarshalText: still reported.
type Ward string

const (
	WardNorth Ward = "north"
	WardSouth Ward = "south"
)

func (w *Ward) MarshalText() ([]byte, error) { return []byte(*w), nil } // want `^string enum Ward declares MarshalText without UnmarshalText; a string enum already marshals as its value, so add MarshalText only beside an UnmarshalText, to pair with it for flag\.TextVar \(go-standards §4\.3\)$`
