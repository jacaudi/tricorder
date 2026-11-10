package fixture

// Deploy reports whether env names a known environment.
func Deploy(env string) bool { return env == "dev" || env == "prod" }
