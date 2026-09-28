package fixture

func produce(out chan int) {
	out <- 1
	close(out)
}
