// Package up060 shows a goroutine started in init.
package up060

import "time"

func init() {
	go tick() // UP-60: goroutine in init
}

func tick() {
	time.Sleep(time.Second)
}
