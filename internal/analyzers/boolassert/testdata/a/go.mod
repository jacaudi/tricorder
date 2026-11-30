module a

go 1.26

require (
	github.com/matryer/is v0.0.0
	github.com/stretchr/testify v0.0.0
)

replace (
	github.com/matryer/is => ../is
	github.com/stretchr/testify => ../../../../../internal/testident/testdata/testify
)
