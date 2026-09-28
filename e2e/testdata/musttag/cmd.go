package musttag

import "github.com/spf13/viper"

type settings struct {
	Port int
}

func load() (settings, error) {
	var s settings
	v := viper.New()
	err := v.Unmarshal(&s)
	return s, err
}
