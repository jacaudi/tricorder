package fixture

import "fmt"

// LoadConfig wraps err after the context; errstring wants the cause last.
func LoadConfig(err error) error {
	return fmt.Errorf("%w: load config", err)
}
