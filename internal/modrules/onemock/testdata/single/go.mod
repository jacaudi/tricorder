module fixture/onemock/single

go 1.26

require (
	github.com/gojuno/minimock/v3 v3.0.0
	github.com/golang/mock v0.0.0
	github.com/stretchr/testify v0.0.0
	go.uber.org/mock v0.0.0
)

replace (
	github.com/gojuno/minimock/v3 => ../stubs/minimock
	github.com/golang/mock => ../stubs/golangmock
	github.com/stretchr/testify => ../stubs/testify
	go.uber.org/mock => ../stubs/ubermock
)
