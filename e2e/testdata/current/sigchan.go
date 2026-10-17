package fixture

// sigchanWait waits for a goroutine that only signals; sigchan wants chan
// struct{} for done.
func sigchanWait() {
	done := make(chan bool)
	go func() { done <- true }()
	<-done
}
