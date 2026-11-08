package fixture

import "fmt"

// describe formats like Sprintf; printfname wants its name to end in f.
func describe(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
