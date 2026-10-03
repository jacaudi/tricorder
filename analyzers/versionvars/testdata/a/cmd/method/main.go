package main

func main() { // want `main package lacks version, commit, date`
	app{}.main()
}

type app struct{}

func (app) main() {}
