// Package libcfg is library code that injects config through struct tags (GS-17).
package libcfg

import (
	"github.com/caarlos0/env/v11"
	mapstructurev2 "github.com/go-viper/mapstructure/v2"
	"github.com/kelseyhightower/envconfig"
	"github.com/mitchellh/mapstructure"
)

// Config is decoded by reflection.
type Config struct {
	Port int `env:"PORT" envconfig:"PORT" mapstructure:"port"`
}

// Load reads the environment through each banned library.
func Load() (Config, error) {
	var c Config
	if err := envconfig.Process("app", &c); err != nil {
		return c, err
	}
	if err := env.Parse(&c); err != nil {
		return c, err
	}
	if err := mapstructure.Decode(map[string]any{}, &c); err != nil {
		return c, err
	}
	if err := mapstructurev2.Decode(map[string]any{}, &c); err != nil {
		return c, err
	}
	return c, nil
}
