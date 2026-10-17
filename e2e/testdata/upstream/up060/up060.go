// Package up060 shows a goroutine started in init.
package up060

import "time"

func init() {
	go tick() //nolint:tricorder // golife: incidental, not UP-61 evidence; UP-60: goroutine in init
}

func tick() {
	time.Sleep(time.Second)
}
