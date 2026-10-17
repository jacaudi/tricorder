package fixture

func golifeSpawn(work func()) {
	go work()
}
