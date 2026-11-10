// Command app loads config under cmd/, where the banned libraries are allowed (GS-17 control).
package main

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type config struct {
	Port int `envconfig:"PORT"`
}

func main() {
	var c config
	if err := envconfig.Process("app", &c); err != nil {
		fmt.Println(err)
	}
}
