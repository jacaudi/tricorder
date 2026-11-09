// Package modcheck loads a whole Go module, with its test variants, and runs
// module-wide rules over it: the checks a one-package go/analysis pass cannot
// make, such as counting an interface's implementations across packages. It
// owns the shared facts those rules need (D236, D240, D242), the
// //tricorder:ignore directive (D238) and the text, JSON and SARIF output
// (D237, D252), so each rule is one small package that imports modcheck and
// never a sibling.
package modcheck
