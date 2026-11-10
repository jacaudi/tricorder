module a

go 1.27

require (
	github.com/stretchr/testify v0.0.0
	golang.org/x/sync v0.0.0
)

replace (
	github.com/stretchr/testify => ../../../../../internal/testident/testdata/testify
	golang.org/x/sync => ./xsync
)
