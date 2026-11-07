// Package ext declares a row type outside the package under test.
package ext

// Row is a table row whose function field is declared in another package.
type Row struct {
	Name  string
	Check func() error
}
