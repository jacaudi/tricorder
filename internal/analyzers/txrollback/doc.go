// Package txrollback reports a transaction from Begin, BeginTx, Beginx or
// BeginTxx that a return, panic, goto, Goexit, test stop or leaving break or
// continue, or the end of its statement list, leaves neither committed nor
// rolled back, where a deferred Rollback would end it (go-standards §10.4).
//
// A transaction is any first result whose type has Commit and Rollback
// methods: database/sql, sqlx, bun and pgx alike. A tx that is returned,
// stored or passed on is not checked: its new owner ends it. A discarded one
// (_, err := db.Begin()) is reported: nothing can end it. A test that then
// checks Begin failed is not.
package txrollback
