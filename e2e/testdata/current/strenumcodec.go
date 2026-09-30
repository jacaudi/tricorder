package fixture

// Env is a deployment environment.
type Env string

const (
	EnvDev  Env = "dev"
	EnvProd Env = "prod"
)

// MarshalJSON writes the environment's name.
func (e Env) MarshalJSON() ([]byte, error) { return []byte(`"` + string(e) + `"`), nil }
