package a

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFatal(t *testing.T) {
	var db *sql.DB
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the t\.Fatal on line 19;`
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("DELETE FROM t"); err != nil {
		t.Fatal(err)
	}
	_ = tx.Commit()
}

func TestDeferred(t *testing.T) {
	var db *sql.DB
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	_, _ = tx.Exec("DELETE FROM t")
}

func TestRequire(t *testing.T) {
	var db *sql.DB
	tx, err := db.Begin()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, _ = tx.Exec("DELETE FROM t")
}

// Only a stop on Begin's own error is skipped.
func TestRequireOther(t *testing.T) {
	var db *sql.DB
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the require\.NoError on line 46;`
	require.NoError(t, context.Canceled)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
}

// A test that expects Begin to fail has no transaction to end.
func TestBeginFails(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	if err == nil {
		t.Fatal("want an error")
	}
}

func TestBeginFailsVar(t *testing.T) {
	var db *sql.DB
	var _, err = db.Begin()
	if err == nil {
		t.Fatal("want an error")
	}
}

func TestBeginFailsRequire(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.Error(t, err)
}

func TestBeginFailsAssert(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	assert.Error(t, err)
}

// The check must stop the test, and expect an error.
func TestBeginFailsLog(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin() // want `^the transaction from Begin is discarded`
	if err == nil {
		t.Log("no error")
	}
}

func TestBeginSucceeds(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin() // want `^the transaction from Begin is discarded`
	require.NoError(t, err)
}

func TestBeginFailsReturn(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin() // want `^the transaction from Begin is discarded`
	if err == nil {
		return
	}
}

func TestBeginOtherError(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin() // want `^the transaction from Begin is discarded`
	require.Error(t, context.Canceled)
	_ = err
}

func TestBeginNotNil(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin() // want `^the transaction from Begin is discarded`
	if err != nil {
		t.Fatal(err)
	}
}

// testify's whole error-asserting family on Begin's err expects it to fail
// (commit bf2c1f0).

var errWant = context.Canceled

func TestBeginFailsErrorf(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.Errorf(t, err, "want %s", "an error")
}

func TestBeginFailsErrorIs(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.ErrorIs(t, err, errWant)
}

func TestBeginFailsErrorIsf(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.ErrorIsf(t, err, errWant, "want %v", errWant)
}

func TestBeginFailsErrorAs(t *testing.T) {
	var db *sql.DB
	var target *sql.TxOptions
	_, err := db.Begin()
	require.ErrorAs(t, err, &target)
}

func TestBeginFailsErrorAsf(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.ErrorAsf(t, err, new(error), "want %s", "a match")
}

func TestBeginFailsErrorContains(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.ErrorContains(t, err, "closed")
}

func TestBeginFailsErrorContainsf(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.ErrorContainsf(t, err, "closed", "want %s", "closed")
}

func TestBeginFailsEqualError(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.EqualError(t, err, "sql: database is closed")
}

func TestBeginFailsEqualErrorf(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.EqualErrorf(t, err, "sql: database is closed", "want %s", "closed")
}

func TestBeginFailsAssertErrorIs(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	assert.ErrorIs(t, err, errWant)
}

func TestBeginFailsMethod(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin()
	require.New(t).ErrorContains(err, "closed")
}

// An assertion outside the family, such as Equal, does not expect a failure.
func TestBeginSucceedsEqual(t *testing.T) {
	var db *sql.DB
	_, err := db.Begin() // want `^the transaction from Begin is discarded`
	require.Equal(t, nil, err)
}
