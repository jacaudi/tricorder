package fixture

import "time"

// timeunitWait sleeps for delay seconds; timeunit wants delay as a
// time.Duration.
func timeunitWait(delay int) {
	time.Sleep(time.Duration(delay) * time.Second)
}
