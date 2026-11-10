package a

import "errors"

type Env string

const (
	EnvDev  Env = "dev"
	EnvProd Env = "prod"
)

func (e Env) MarshalJSON() ([]byte, error) { return []byte(`"` + string(e) + `"`), nil } // want `string enum Env declares MarshalJSON; a string enum already marshals as its value, so delete it`

func (e *Env) UnmarshalJSON([]byte) error { return nil } // want `string enum Env declares UnmarshalJSON; validate in UnmarshalText`

type Region string

const (
	RegionEast Region = "east"
	RegionWest Region = "west"
)

func (r *Region) MarshalText() ([]byte, error) { return []byte(*r), nil } // want `string enum Region declares MarshalText`

func (r *Region) UnmarshalText(text []byte) error {
	switch Region(text) {
	case RegionEast, RegionWest:
		*r = Region(text)
		return nil
	default:
		return errors.New("unknown region")
	}
}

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
