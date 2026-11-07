package a

// otherFileRow is declared away from the loop that calls its function field,
// so the field is not reported.
type otherFileRow struct {
	check func()
}
