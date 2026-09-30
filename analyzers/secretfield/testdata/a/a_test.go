package a

type testClient struct {
	token Secret
}

type TestConfig struct {
	Password string `mapstructure:"password"`
}
